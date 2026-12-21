package feature

import (
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
)

func TestTheHistoryTellsWhoChangedTheStatus(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	ctx := app.Context()
	grace, err := strata.Query[*models.User](ctx).Where(models.UserColName, "Grace Hopper").FirstOrFail(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ticket := ticketURL(t, app, "Front wheel arrived bent")

	app.ActingAs(grace).Patch(ticket+"/status", map[string]any{"status": "waiting", "agent_id": ""}).AssertRedirect(ticket)
	app.Get(ticket).AssertSeeText("Grace Hopper changed the status from Waiting for us to Waiting for customer",
		"Grace Hopper took Grace Hopper off the ticket")
}

func TestOnlyRealChangesMakeHistory(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder", "TicketSeeder") // the seeder mutes model events
	app.AssertDatabaseCount("ticket_events", 0)

	app.Post("/tickets", map[string]any{
		"email": "new@example.com", "subject": "Where is my order?", "priority": "low",
		"message": "I ordered a bell two weeks ago.",
	}).AssertSessionHasNoErrors()
	app.AssertDatabaseCount("ticket_events", 1).
		AssertDatabaseHas("ticket_events", map[string]any{"what": "opened", "user_id": nil})
}

// A ticket without history says so, instead of an empty list.
func TestNoHistoryYet(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder")
	app.Get(ticketURL(t, app, "Front wheel arrived bent")).AssertOk().AssertSee("No changes yet.")
}
