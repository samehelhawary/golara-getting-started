package feature

import (
	"testing"

	"github.com/samehelhawary/golara-framework/view"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
	"helpdesk/resources/views"
)

func TestTheDeskLayout(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")

	app.Get("/tickets").AssertOk().
		AssertSeeHTML("<title>Tickets - ").
		AssertSee("Late") // the other parts depend on the time of day

	// Only the list: no layout around it.
	app.Get("/tickets?part=list").AssertOk().AssertSee("Front wheel arrived bent").AssertDontSee("<html")
}

func TestAnEmptyListSaysSo(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	page, err := view.RenderString(app.Context(), "tickets.index", views.TicketsIndexData{Tickets: []*models.Ticket{}})
	if err != nil {
		t.Fatal(err)
	}
	if !contains(page, "You've answered everyone") {
		t.Errorf("the empty list has no message:")
	}
}
