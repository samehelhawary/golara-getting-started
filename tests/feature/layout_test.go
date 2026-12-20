package feature

import (
	"testing"

	"github.com/samehelhawary/golara-framework/view"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/example"
	"helpdesk/bootstrap"
	"helpdesk/resources/views"
)

func TestTheDeskLayout(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	app.Get("/tickets").AssertOk().
		AssertSeeHTML("<title>Tickets - ").
		AssertSee("Late") // the other parts depend on the time of day

	// Only the list: no layout around it.
	app.Get("/tickets?part=list").AssertOk().AssertSee("1048").AssertDontSee("<html")
}

func TestAnEmptyListSaysSo(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	page, err := view.RenderString(app.Context(), "tickets.index", views.TicketsIndexData{Tickets: []example.Ticket{}})
	if err != nil {
		t.Fatal(err)
	}
	if !contains(page, "You've answered everyone") {
		t.Errorf("the empty list has no message:")
	}
}
