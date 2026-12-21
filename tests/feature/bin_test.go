package feature

import (
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/support/chrono"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
)

func TestTheBin(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder")
	ticket := ticketURL(t, app, "Front wheel arrived bent")

	app.Get("/tickets").AssertSeeInOrder("Open", "6")
	app.Delete(ticket, nil).AssertRedirect("/tickets")
	app.AssertSoftDeletedIn("tickets", map[string]any{"subject": "Front wheel arrived bent"}, "deleted_at")

	// Gone from the list, and from the numbers: the query builder of the
	// numbers has to leave the bin out itself.
	app.Get("/tickets").AssertSee("in the bin").AssertDontSee("Front wheel arrived bent").AssertSeeInOrder("Open", "5")
	app.Get(ticket).AssertNotFound()
	app.Get("/tickets/bin").AssertOk().AssertSee("Front wheel arrived bent", "Ada Lovelace")

	app.Post(ticket+"/restore", nil).AssertRedirect(ticket)
	app.AssertNotSoftDeletedIn("tickets", map[string]any{"subject": "Front wheel arrived bent"}, "deleted_at")
	app.Get("/tickets/bin").AssertSee("The bin is empty")
}

func TestOldTicketsLeaveTheBin(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	ctx := app.Context()
	tickets, err := strata.Query[*models.Ticket](ctx).OrderBy(models.TicketColID).Limit(2).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	old, recent := tickets[0], tickets[1]
	for _, ticket := range tickets {
		if err := strata.Delete(ctx, ticket); err != nil {
			t.Fatal(err)
		}
	}
	// The first has been in the bin for 31 days, the second for 29.
	if _, err := strata.Query[*models.Ticket](ctx).OnlyTrashed().Where(models.TicketColID, old.ID).
		Update(ctx, map[string]any{models.TicketColDeletedAt: time.Now().AddDate(0, 0, -31)}); err != nil {
		t.Fatal(err)
	}
	if _, err := strata.Query[*models.Ticket](ctx).OnlyTrashed().Where(models.TicketColID, recent.ID).
		Update(ctx, map[string]any{models.TicketColDeletedAt: time.Now().AddDate(0, 0, -29)}); err != nil {
		t.Fatal(err)
	}

	app.Command("model:prune").AssertExitCode(0)
	app.AssertDatabaseMissing("tickets", map[string]any{"id": old.ID}).
		AssertDatabaseHas("tickets", map[string]any{"id": recent.ID}).
		AssertDatabaseMissing("replies", map[string]any{"ticket_id": old.ID})
}

func TestTheScopes(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder")
	ctx := app.Context()
	open, err := strata.Query[*models.Ticket](ctx).Scope(models.Open).Count(ctx)
	if err != nil || open != 6 {
		t.Fatalf("open: %d, %v", open, err)
	}
	late, err := strata.Query[*models.Ticket](ctx).Scope(models.LateAt(chrono.Now(ctx))).Count(ctx)
	if err != nil || late != 2 {
		t.Fatalf("late: %d, %v", late, err)
	}
	app.Get("/tickets?late=1").AssertOk().AssertDontSee("Tomorrow or later").AssertSeeHTML(`aria-pressed="true"`)
}
