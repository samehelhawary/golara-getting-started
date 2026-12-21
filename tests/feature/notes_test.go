package feature

import (
	"regexp"
	"testing"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

func TestOneNoteBoxInTwoPlaces(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder")
	ticket := ticketURL(t, app, "Front wheel arrived bent")

	app.Post(ticket+"/comments", map[string]any{"body": "Refund approved."}).AssertRedirect(ticket)
	app.AssertDatabaseHas("comments", map[string]any{"commentable_type": "ticket", "body": "Refund approved."})

	// The ticket links to its customer, whose page has the same box.
	page := app.Get(ticket).AssertOk().AssertSee("Refund approved.").Body()
	customer := string(regexp.MustCompile(`/customers/\d+`).Find(page))
	if customer == "" {
		t.Fatal("the ticket page has no link to its customer")
	}

	app.Post(customer+"/comments", map[string]any{"body": "Calls after 17:00."}).AssertRedirect(customer)
	app.AssertDatabaseHas("comments", map[string]any{"commentable_type": "customer", "body": "Calls after 17:00."})
	app.Get(customer).AssertOk().AssertSee("Ada Lovelace", "Front wheel arrived bent", "Calls after 17:00.").
		AssertDontSee("Refund approved.") // each place has its own notes

	app.Post(customer+"/comments", map[string]any{"body": ""}).AssertSessionHasErrors("body")
}

func TestTagsAreSynced(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder")
	ticket := ticketURL(t, app, "Front wheel arrived bent")

	app.Post(ticket+"/tags", map[string]any{"tags": "Refund, wheels, refund"}).AssertRedirect(ticket)
	app.AssertDatabaseCount("tag_ticket", 2)
	app.Get(ticket).AssertSeeHTML(`value="refund, wheels"`)

	// Leaving a word out removes it from the ticket; the tag itself stays.
	app.Post(ticket+"/tags", map[string]any{"tags": "wheels"})
	app.AssertDatabaseCount("tag_ticket", 1).AssertDatabaseCount("tags", 2)
}
