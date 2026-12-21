package feature

import (
	"context"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/http/client"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
)

// withDirectory gives the test a directory to call; FakeHTTP answers for it.
var withDirectory = gtest.Config("services.directory.url", "http://directory.test")

func person(email, name, company, zone string) map[string]any {
	return map[string]any{"email": email, "name": name, "company": company, "time_zone": zone}
}

func newTicketFrom(app *gtest.App, email string) *gtest.Response {
	return app.Post("/tickets", map[string]any{
		"email": email, "subject": "Gears skip on the hill", "priority": "normal",
		"message": "The gears skip when I climb, since the last service.",
	})
}

func customerByEmail(t *testing.T, app *gtest.App, email string) *models.Customer {
	t.Helper()
	c, found, err := strata.Query[*models.Customer](app.Context()).Where(models.CustomerColEmail, email).First(app.Context())
	if err != nil || !found {
		t.Fatalf("customer %s: %v, %v", email, found, err)
	}
	return c
}

// A new customer's company and time zone come from the directory.
func TestTheDirectoryFillsInANewCustomer(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), withDirectory)
	app.Seed("StorySeeder")
	directory := gtest.FakeHTTP(app, client.FakeMap{
		"directory.test/v1/people/lena.berg@example.com": client.ResponseOf(person("lena.berg@example.com", "Lena Berg", "Fjord Fietsen", "Europe/Berlin")),
	}).PreventStrayRequests()

	newTicketFrom(app, "lena.berg@example.com").AssertSessionHasNoErrors()

	directory.AssertSent(t, func(r *client.Request, _ *client.Response) bool {
		return r.HasHeader("Authorization", "Bearer test-key")
	})
	lena := customerByEmail(t, app, "lena.berg@example.com")
	if lena.Name != "Lena Berg" || lena.Company == nil || *lena.Company != "Fjord Fietsen" || lena.LookedUpAt == nil {
		t.Fatalf("lena: %+v", lena)
	}
	signIn(t, app)
	app.TravelTo(time.Date(2026, 12, 21, 11, 36, 0, 0, time.UTC))
	app.Get(ticketURL(t, app, "Gears skip on the hill")).AssertOk().
		AssertSeeText("Fjord Fietsen", "12:36 in Berlin")
}

// The directory is down: the ticket still arrives, and its page works;
// the lookup is tried again later.
func TestTheTicketArrivesWhileTheDirectoryIsDown(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), withDirectory)
	app.Seed("StorySeeder")
	sleeps := gtest.FakeSleep(app)
	gtest.FakeHTTP(app, client.FakeMap{"directory.test/*": context.DeadlineExceeded})

	newTicketFrom(app, "lena.berg@example.com").AssertSessionHasNoErrors()

	sleeps.AssertSequence(t, 300*time.Millisecond, 300*time.Millisecond) // three tries
	lena := customerByEmail(t, app, "lena.berg@example.com")
	if lena.LookedUpAt != nil || lena.Company != nil {
		t.Fatalf("lena looked up while the directory was down: %+v", lena)
	}
	signIn(t, app)
	app.Get(ticketURL(t, app, "Gears skip on the hill")).AssertOk().
		AssertSeeText("lena.berg").AssertDontSeeText("Their time")
}

// The command asks about many customers at once. An address the directory
// doesn't know is looked up too, and a busy answer is tried again.
func TestTheCommandLooksUpEveryCustomer(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), withDirectory)
	app.Seed("StorySeeder")
	gtest.FakeSleep(app)
	gtest.FakeHTTP(app, client.FakeMap{
		"directory.test/v1/people/ada.lovelace@example.com": client.Sequence().PushStatus(503).
			Push(person("ada.lovelace@example.com", "Ada Lovelace", "Lovelace Cycles", "Europe/London")),
		"directory.test/*": client.ResponseOf(map[string]any{"message": "Nobody with that address."}, 404),
	}).PreventStrayRequests()

	app.Command("customers:look-up", "--at-once=3").ExpectsOutputToContain("Looked up 5 customers").AssertSuccessful()

	ada := customerByEmail(t, app, "ada.lovelace@example.com")
	if ada.Company == nil || *ada.Company != "Lovelace Cycles" || ada.TimeZone == nil || *ada.TimeZone != "Europe/London" {
		t.Fatalf("ada: %+v", ada)
	}
	mary := customerByEmail(t, app, "mary.jackson@example.com")
	if mary.LookedUpAt == nil || mary.Company != nil {
		t.Fatalf("mary: %+v", mary)
	}
	app.Command("customers:look-up").ExpectsOutputToContain("Looked up 0 customers").AssertSuccessful()
}
