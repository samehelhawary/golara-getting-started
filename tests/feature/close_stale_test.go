package feature

import (
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/enums"
	"helpdesk/app/models"
	"helpdesk/bootstrap"
)

// waiting counts the tickets that still wait for their customer.
func waiting(t *testing.T, app *gtest.App) int64 {
	t.Helper()
	n, err := strata.Query[*models.Ticket](app.Context()).Where(models.TicketColStatus, enums.StatusWaiting).Count(app.Context())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// The command asks first; no closes nothing and exits with 2. Yes closes
// the 120 old tickets, all of them, and none of this week's.
func TestCloseStaleTickets(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder", "TicketSeeder")
	recent := waiting(t, app)
	app.Seed("StaleSeeder")

	app.Command("tickets:close-stale").
		ExpectsConfirmation("Close 120 tickets that have waited more than 14 days?", false).
		ExpectsOutputToContain("Nothing was closed.").
		AssertExitCode(2)
	if got := waiting(t, app); got != recent+120 {
		t.Fatalf("waiting = %d, want %d", got, recent+120)
	}

	app.Command("tickets:close-stale").
		ExpectsConfirmation("Close 120 tickets that have waited more than 14 days?", true).
		ExpectsOutputToContain("Closed 120 tickets").
		AssertExitCode(0)
	if got := waiting(t, app); got != recent {
		t.Errorf("waiting = %d, want this week's %d", got, recent)
	}

	// Nothing left; with --force there is nothing to ask.
	app.Command("tickets:close-stale", "--force").ExpectsOutput("No ticket has waited more than 14 days.").AssertExitCode(0)
}

// A customer who wrote back last week keeps the ticket open, however old.
func TestAnAnswerKeepsATicketOpen(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder", "StaleSeeder")
	ctx := app.Context()
	old, _, err := strata.Query[*models.Ticket](ctx).Where(models.TicketColStatus, enums.StatusWaiting).OrderBy(models.TicketColCreatedAt).First(ctx) // the oldest
	if err != nil {
		t.Fatal(err)
	}
	if err := strata.Save(ctx, &models.Reply{TicketID: old.ID, Body: "Sorry, I was away. It still rattles."}); err != nil {
		t.Fatal(err)
	}

	app.Command("tickets:close-stale", "--force").ExpectsOutputToContain("Closed 119 tickets").AssertExitCode(0)
	if again, _, _ := strata.Find[*models.Ticket](ctx, old.ID); again.Status != enums.StatusWaiting {
		t.Errorf("the answered ticket is %s", again.Status)
	}
}

// Days must be a number.
func TestCloseStaleNeedsANumber(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App)
	app.Command("tickets:close-stale", "two").
		ExpectsOutputToContain(`days must be a positive number, got "two"`).
		AssertExitCode(1)
}
