package feature

import (
	"github.com/samehelhawary/golara-framework/database/strata"
	"helpdesk/app/desk"
	"testing"

	"github.com/samehelhawary/golara-framework/view"

	"github.com/samehelhawary/golara-framework/pagination"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
	"helpdesk/resources/views"
)

func TestTheDeskLayout(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder")

	// Which parts the list has depends on the time of day ("Later today"
	// is empty late in the evening), so ask desk.Groups, then check that
	// the page shows those parts, in that order.
	ctx := app.Context()
	open, err := strata.Query[*models.Ticket](ctx).Where(models.TicketColStatus, "<>", "solved").OrderBy(models.TicketColDueAt).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, g := range desk.Groups(open) {
		names = append(names, g.Name)
	}
	if len(names) < 2 || names[0] != "Late" {
		t.Fatalf("groups: %v", names)
	}
	app.Get("/tickets").AssertOk().
		AssertSeeHTML("<title>Tickets - ").
		AssertSeeInOrder(names...)

	// Only the list: no layout around it.
	app.Get("/tickets?part=list").AssertOk().AssertSee("Front wheel arrived bent").AssertDontSee("<html")
}

func TestAnEmptyListSaysSo(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	page, err := view.RenderString(app.Context(), "tickets.index", views.TicketsIndexData{Page: pagination.NewLengthAware(app.Context(), []*models.Ticket{}, 0, 20, 1, pagination.Options{Path: "/tickets"})})
	if err != nil {
		t.Fatal(err)
	}
	if !contains(page, "You've answered everyone") {
		t.Errorf("the empty list has no message:")
	}
}
