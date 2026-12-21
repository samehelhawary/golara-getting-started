package feature

import (
	"html"
	"strings"
	"testing"

	"github.com/samehelhawary/golara-framework/view"

	"github.com/samehelhawary/golara-framework/pagination"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
	"helpdesk/resources/views"
)

func TestTheTicketPages(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder")

	app.Get("/tickets").AssertOk().AssertSeeInOrder("Brakes don't hold", "min late", "Front wheel arrived bent", "min left")
	app.Get(ticketURL(t, app, "Front wheel arrived bent")).AssertOk().AssertSee("The money, please.", "Answer by")
}

func TestWhatPeopleWriteIsNeverCode(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	evil := &models.Ticket{Subject: "<script>alert(1)</script>", Customer: &models.Customer{Name: "<b>Eve</b>"}}
	page, err := view.RenderString(app.Context(), "tickets.index", views.TicketsIndexData{Page: pagination.NewLengthAware(app.Context(), []*models.Ticket{evil}, 1, 20, 1, pagination.Options{Path: "/tickets"})})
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
