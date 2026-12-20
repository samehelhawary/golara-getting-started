package feature

import (
	"html"
	"strings"
	"testing"

	"github.com/samehelhawary/golara-framework/view"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/example"
	"helpdesk/bootstrap"
	"helpdesk/resources/views"
)

func TestTheTicketPages(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	app.Get("/tickets").AssertOk().AssertSeeInOrder("1042", "min late", "1048", "min left")
	app.Get("/tickets/1048").AssertOk().AssertSee("The money, please.", "Answer by")
}

func TestWhatPeopleWriteIsNeverCode(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	evil := example.Ticket{Number: 1, Subject: "<script>alert(1)</script>"}
	page, err := view.RenderString(app.Context(), "tickets.index", views.TicketsIndexData{Tickets: []example.Ticket{evil}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(page, evil.Subject) {
		t.Error("the page would run this script")
	}
}

// contains tells whether a page shows the text, as a browser would.
func contains(page, text string) bool {
	return strings.Contains(html.UnescapeString(page), text)
}
