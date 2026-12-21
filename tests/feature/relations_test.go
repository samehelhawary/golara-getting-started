package feature

import (
	"fmt"
	"testing"
	"time"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	"helpdesk/bootstrap"
)

func TestTheListRunsAFewQueriesForFiftyTickets(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	for i := range 50 {
		_, err := desk.OpenTicket(app.Context(), desk.NewTicket{
			Email: fmt.Sprintf("customer%d@example.com", i), Subject: fmt.Sprintf("Question %d", i),
			Priority: "normal", Due: time.Now().Add(time.Duration(i) * time.Hour),
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	// The numbers, the count for the pages, one page of tickets, and their
	// customers. (No ticket has an agent yet, so the agents need no query.)
	// Since episode 42, one more: the unread news on the bell.
	app.ExpectsDatabaseQueryCount(5)
	app.Get("/tickets").AssertOk().AssertSee("customer0", "customer19").AssertDontSee("customer20")
}

func TestATicketShowsItsConversation(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder")

	app.Get(ticketURL(t, app, "Front wheel arrived bent")).AssertOk().
		AssertSeeInOrder("Ada Lovelace", "the front wheel is bent", "Grace Hopper", "money back", "Ada Lovelace", "The money, please.")
	app.Get("/tickets/7777").AssertNotFound()
}
