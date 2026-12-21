package feature

import (
	"fmt"
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"
	gevents "github.com/samehelhawary/golara-framework/events"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/enums"
	"helpdesk/app/events"
	"helpdesk/app/models"
	"helpdesk/database/factories"
)

// signInAs signs in through the login form, as a person does.
func signInAs(t *testing.T, app *gtest.App, email string) *gtest.Response {
	t.Helper()
	return app.Post("/login", map[string]any{"email": email, "password": "password"}).AssertOk()
}

// The whole life of a ticket, through the pages, as the customer and the
// agent use them: sent, taken, answered twice, solved (episode 73).
func TestTheWholeLifeOfATicket(t *testing.T) {
	t.Parallel()
	app := newApp(t, gtest.RefreshDatabase())
	// A take is announced in Redis (episode 52). The test fakes that event:
	// it checks the take is announced, and needs no Redis.
	taken := gtest.FakeEvents(app, gevents.FakeOnly(gevents.Type[events.TicketTaken]()))
	ctx := app.Context()
	// From here on, every request follows its redirects, as a browser does:
	// each response is the page the person sees in the end.
	app.FollowingRedirects()
	grace, err := factories.UserFactory.CreateOne(ctx, map[string]any{"name": "Grace Hopper", "email": "grace@northlight.test", "role": enums.RoleAgent})
	if err != nil {
		t.Fatal(err)
	}

	// Ada sends a ticket from the help centre, without an account.
	app.Post("/tickets", newTicket()).AssertOk().
		AssertSee("We got your ticket").AssertSee("Brake pads worn after a week")
	ticket, found, err := strata.Query[*models.Ticket](ctx).First(ctx)
	if err != nil || !found {
		t.Fatalf("no ticket: %v", err)
	}
	page := fmt.Sprintf("/tickets/%d", ticket.ID)
	app.AssertDatabaseHas("tickets", map[string]any{"id": ticket.ID, "status": enums.StatusNew, "agent_id": nil})

	// Grace signs in, finds it in the list and takes it.
	signInAs(t, app, "grace@northlight.test")
	app.Get("/tickets").AssertOk().AssertSee("Brake pads worn after a week")
	app.Post(page+"/take", nil).AssertOk().AssertSee("Grace Hopper")
	app.AssertDatabaseHas("tickets", map[string]any{"id": ticket.ID, "agent_id": grace.ID})
	gevents.AssertDispatchedTimes[events.TicketTaken](t, taken, 1)

	// She answers.
	app.Post(page+"/replies", map[string]any{"message": "Please send a photo of the pads."}).
		AssertOk().AssertSee("Your reply is on the ticket.").AssertSee("Please send a photo of the pads.")
	app.Post("/logout", nil)

	// Ada makes an account with the same address, and answers too.
	customerAccount(t, app, "ada.lovelace@example.com")
	signInAs(t, app, "ada.lovelace@example.com")
	app.Post(page+"/replies", map[string]any{"message": "Here it is: they are worn to the metal."}).
		AssertOk().AssertSee("Please send a photo of the pads.").AssertSee("Here it is: they are worn to the metal.")
	app.Post("/logout", nil)

	// Grace solves it.
	signInAs(t, app, "grace@northlight.test")
	app.Patch(page+"/status", map[string]any{"status": "solved", "agent_id": grace.ID}).AssertOk().AssertSee("Solved")

	app.AssertDatabaseHas("tickets", map[string]any{"id": ticket.ID, "status": enums.StatusSolved}).
		AssertDatabaseCount("replies", 3) // Ada's first message, Grace's answer, Ada's answer
}

// A fresh schema for this test alone: DatabaseMigrations runs migrate:fresh
// before it and rolls every migration back after it, so each down step
// runs too.
func TestTheMigrationsGoBothWays(t *testing.T) {
	t.Parallel()
	app := newApp(t, gtest.DatabaseMigrations())
	app.AssertDatabaseCount("shops", 2) // the migration adds Northlight and Harbour
	app.Command("migrate:rollback --step=1").AssertExitCode(0)
	app.Command("migrate").AssertExitCode(0)
}
