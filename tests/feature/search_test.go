package feature

import (
	"net/url"
	"strings"
	"testing"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

// The search finds subjects, customers and numbers, and only among the
// tickets the status allows.
func TestTheSearch(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder")

	app.Get("/tickets?q=WHEEL").AssertOk().
		AssertSee("Front wheel arrived bent").AssertDontSee("Refund still not on my card").
		AssertSeeText("1 to 1 of 1 tickets", "Clear")
	app.Get("/tickets?q=lovelace").AssertSee("Front wheel arrived bent")      // the customer's name
	app.Get("/tickets?q=ada.lovelace@").AssertSee("Front wheel arrived bent") // the customer's email
	number := strings.TrimPrefix(ticketURL(t, app, "Front wheel arrived bent"), "/tickets/")
	app.Get("/tickets?q=%23" + number).AssertSee("Front wheel arrived bent") // #1003

	// Solved tickets are found only when the status asks for them.
	app.Get("/tickets?q=zzz").AssertSeeText("No tickets", "Nothing found")
	app.Get("/tickets?status=all").AssertDontSee("You've answered everyone")
}

// Pages stay in the address, and their links keep the filters.
func TestPagesKeepTheFilters(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder", "TicketSeeder")

	res := app.Get("/tickets?late=1&page=2").AssertOk()
	res.AssertSeeText("21 to")                                             // the second page starts at 21
	res.AssertSeeHTML(`href="http://localhost/tickets?late=1&amp;page=1"`) // back to page 1, still late
	app.Get("/tickets?page=99").AssertOk().AssertSeeText("There is no page 99", "The tickets end on page 13")
}

// Programs get the tickets with a cursor: no count, and the next page
// starts after the last ticket.
func TestProgramsReadWithACursor(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder", "TicketSeeder")

	first := app.GetJSON("/tickets").AssertOk().AssertJSONCount(50, "data")
	next, _ := first.JSON("next_page_url").(string)
	u, err := url.Parse(next)
	if err != nil || u.Query().Get("cursor") == "" {
		t.Fatalf("next_page_url = %q, want a cursor", next)
	}
	if first.JSON("total") != nil {
		t.Errorf("a cursor page has no total")
	}
	second := app.GetJSON(u.RequestURI()).AssertOk()
	if second.JSON("data.0.id") == first.JSON("data.49.id") {
		t.Errorf("the second page repeats the last ticket")
	}
}

// The bin pages without counting.
func TestTheBinHasSimplePages(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder")
	app.Delete(ticketURL(t, app, "Front wheel arrived bent"), nil)
	app.Get("/tickets/bin").AssertOk().AssertSee("Front wheel arrived bent").AssertDontSee("Go to page")
}
