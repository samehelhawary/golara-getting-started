package feature

import (
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/support/chrono"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	"helpdesk/bootstrap"
)

// bridgeVersion is the asset version of the first visit, which the
// Bridge client sends with every visit after it.
func bridgeVersion(t *testing.T, app *gtest.App, uri string) string {
	t.Helper()
	p, ok := app.Get(uri).BridgePage()
	if !ok {
		t.Fatalf("%s is not a Bridge page", uri)
	}
	return p.Version
}

// bridgeVisit is a visit the Bridge client makes after the first page.
func bridgeVisit(app *gtest.App, version, uri string, more ...map[string]string) *gtest.Response {
	h := map[string]string{"X-Bridge": "true", "X-Bridge-Version": version}
	for _, m := range more {
		for k, v := range m {
			h[k] = v
		}
	}
	return app.Get(uri, h)
}

// A manager changes the rules; the next ticket gets them.
func TestManagersChangeTheDeadlineRules(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signInAdmin(t, app)
	app.Get("/manager/rules").AssertOk().AssertBridge("Manager/Rules", map[string]any{"rules.urgent": 2, "rules.low": 30})

	app.Put("/manager/rules", map[string]any{"urgent": 1, "high": 4, "normal": 10, "low": 30, "opens": 8, "closes": 18}).
		AssertRedirect("/manager/rules")
	app.Get("/manager/rules").AssertBridge("Manager/Rules", map[string]any{"rules.urgent": 1, "status": "Saved. New tickets get the new rules."})

	rules, err := desk.Policy(app.Context())
	if err != nil || rules.Urgent != 1 || rules.High != 4 {
		t.Fatalf("the policy after saving: %+v, %v", rules, err)
	}
	// The form for a new ticket promises the new times.
	app.Get("/tickets/create").AssertOk().AssertSeeText("1 hour").AssertSeeText("4 hours").AssertDontSeeText("2 hours")
}

// A more urgent ticket never gets more time; the errors come back to the
// form, which keeps what was typed.
func TestTheRulesAreChecked(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signInAdmin(t, app)
	v := bridgeVersion(t, app, "/manager/rules")
	app.Put("/manager/rules", map[string]any{"urgent": 8, "high": 4, "normal": 10, "low": 30, "opens": 18, "closes": 8}).
		AssertRedirect("/manager/rules")
	bridgeVisit(app, v, "/manager/rules").AssertBridge("Manager/Rules", map[string]any{
		"errors.high":   "High can't get less time than urgent.",
		"errors.closes": "The shop must close after it opens.",
		"rules.urgent":  2, // not saved
	})
}

// The holidays form names its error bag: its errors come under that name,
// so the rules form doesn't show them (fixed in Golara v1.7.23).
func TestAHolidayFormHasItsOwnErrors(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signInAdmin(t, app)
	v := bridgeVersion(t, app, "/manager/rules")
	app.Post("/manager/holidays", map[string]any{"date": "2025-12-26", "name": ""}).AssertRedirect("/manager/rules")
	bridgeVisit(app, v, "/manager/rules", map[string]string{"X-Bridge-Error-Bag": "holiday"}).
		AssertBridge("Manager/Rules", map[string]any{
			"errors.holiday.date": "Choose today or a day after.",
			"errors.holiday.name": "Name the holiday, such as Boxing Day.",
		}).
		AssertBridgeMissing("errors.date")

	// A good one is a holiday from then on: no working hours count on it.
	// Three days ahead, or the next day that isn't a holiday already.
	before, err := desk.Policy(app.Context())
	if err != nil {
		t.Fatal(err)
	}
	next := chrono.Now(app.Context()).AddDate(0, 0, 3)
	for before.Holidays[next.Format(time.DateOnly)] != "" {
		next = next.AddDate(0, 0, 1)
	}
	day := next.Format(time.DateOnly)
	app.Post("/manager/holidays", map[string]any{"date": day, "name": "Shop party"}).AssertRedirect("/manager/rules")
	rules, err := desk.Policy(app.Context())
	if err != nil || rules.Holidays[day] != "Shop party" {
		t.Fatalf("holidays after adding: %v, %v", rules.Holidays, err)
	}
}

// A partial reload sends only the props asked for: the forms keep theirs.
func TestOnlyTheNumbersReload(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	signInAdmin(t, app)
	r := bridgeVisit(app, bridgeVersion(t, app, "/manager/rules"), "/manager/rules", map[string]string{
		"X-Bridge-Partial-Component": "Manager/Rules",
		"X-Bridge-Partial-Data":      "numbers",
	}).AssertOk().AssertBridge("Manager/Rules", map[string]any{"numbers.open": 6}).
		AssertBridgeMissing("rules", "holidays")
	p, _ := r.BridgePage()
	if _, ok := p.Props["numbers"].(map[string]any)["due"].(map[string]any)["urgent"]; !ok {
		t.Errorf("numbers: %v", p.Props["numbers"])
	}
}
