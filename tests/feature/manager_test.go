package feature

import (
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/support/chrono"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	"helpdesk/app/models"
	"helpdesk/bootstrap"
	"helpdesk/database/factories"
)

// The first visit is HTML with the page inside; the props are the
// dashboard's numbers, and of the user only what the layout shows.
func TestTheManagersDashboard(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	admin := signInAdmin(t, app)
	n, err := desk.CountNumbers(app.Context(), chrono.Now(app.Context()))
	if err != nil {
		t.Fatal(err)
	}

	page := app.Get("/manager").AssertOk().
		AssertBridge("Manager/Dashboard", map[string]any{
			"numbers.open":       n.Open,
			"auth.user.name":     admin.Name,
			"auth.user.initials": models.Initials(admin.Name),
		}).
		AssertBridgeMissing("auth.user.email", "auth.user.password")
	p, _ := page.BridgePage()
	numbers := p.Props["numbers"].(map[string]any)
	if days := numbers["days"].([]any); len(days) != desk.ChartDays {
		t.Errorf("%d days on the chart, want %d", len(days), desk.ChartDays)
	}

	// From page to page: JSON, with the same layout's props.
	app.WithHeaders(map[string]string{"X-Bridge": "true", "X-Bridge-Version": p.Version}).
		Get("/manager/agents").AssertOk().AssertHeader("Content-Type", "application/json").
		AssertBridge("Manager/Agents", map[string]any{"auth.user.name": admin.Name})
}

// Only admins see it.
func TestAgentsDontSeeTheManagersPages(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Get("/manager").AssertForbidden()
}

// A Bridge visit that ends at a Katana page, such as the sign-in page
// after the session ran out, loads it in full instead of in a dialog.
func TestABridgeVisitLeavesForKatanaPages(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.WithHeader("X-Bridge", "true").Get("/login").
		AssertStatus(409).AssertHeader("X-Bridge-Location", "http://localhost/login")
}

// The first answer is the median wait for the team's first reply.
func TestTheFirstAnswerIsTheMedian(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	ctx := app.Context()
	agent := signIn(t, app)
	customer, err := factories.CustomerFactory.CreateOne(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := chrono.Now(ctx)
	for _, wait := range []time.Duration{10 * time.Minute, 30 * time.Minute, 4 * time.Hour} {
		opened := now.Add(-5 * time.Hour)
		ticket, err := factories.TicketFactory.CreateOne(ctx, func(t *models.Ticket) { t.CustomerID, t.CreatedAt = customer.ID, opened })
		if err != nil {
			t.Fatal(err)
		}
		// The customer's own message first: it isn't an answer.
		for _, r := range []*models.Reply{{TicketID: ticket.ID, Body: "Hello?"}, {TicketID: ticket.ID, UserID: &agent.ID, Body: "Hi!"}} {
			r.CreatedAt = opened.Add(time.Minute)
			if r.UserID != nil {
				r.CreatedAt = opened.Add(wait)
			}
			if err := strata.Save(ctx, r); err != nil {
				t.Fatal(err)
			}
		}
	}
	d, err := desk.ManagerDashboard(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if d.FirstAnswer != 30 {
		t.Errorf("first answer %d minutes, want the median, 30", d.FirstAnswer)
	}
}
