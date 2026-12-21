package feature

import (
	"testing"

	"github.com/samehelhawary/golara-framework/contrib/apitokens"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	"helpdesk/bootstrap"
)

// A customer's program asks for a token with the customer's password, and
// reads their tickets with it.
func TestAProgramGetsATokenAndReadsTheTickets(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	customerAccount(t, app, "ada.lovelace@example.com") // the factory's password: "password"

	app.PostJSON("/api/tokens", map[string]any{"email": "ada.lovelace@example.com", "password": "wrong", "device_name": "my shop"}).
		AssertStatus(422)
	res := app.PostJSON("/api/tokens", map[string]any{"email": "ada.lovelace@example.com", "password": "password", "device_name": "my shop"}).
		AssertCreated()
	token, _ := res.JSON("token").(string)
	if token == "" {
		t.Fatalf("no token in %s", res.Body())
	}

	app.WithToken(token).GetJSON("/api/tickets").AssertOk().
		AssertJSONCount(1, "data").
		AssertJSONPath("data.0.subject", "Front wheel arrived bent").
		AssertJSONPath("meta.total", float64(1)) // only hers, of the six
}

// The API shows a customer what the site shows them: their own tickets,
// and none of the team's notes, deadlines or history.
func TestTheAPIShowsOnlyWhatTheCustomerMaySee(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	own := ticketURL(t, app, "Front wheel arrived bent")
	other := ticketURL(t, app, "Brakes don't hold after the repair")
	app.WithContext(apitokens.ActingAs(customerAccount(t, app, "ada.lovelace@example.com"), desk.CanRead, desk.CanWrite))

	app.GetJSON("/api"+own).AssertOk().
		AssertJSONPath("data.subject", "Front wheel arrived bent").
		AssertJSONPath("data.replies.0.from", "customer").
		AssertJSONMissingPath("data.due_at").
		AssertJSONMissingPath("data.agent_id").
		AssertJSONMissingPath("data.comments").
		AssertJSONMissingPath("data.history")
	// Someone else's ticket is "not found", like one that doesn't exist.
	app.GetJSON("/api"+other).AssertNotFound().AssertJSONPath("message", "Not Found")
	app.GetJSON("/api/tickets/999999").AssertNotFound().AssertJSONPath("message", "Not Found")
}

// A program opens a ticket and answers on it, with the form's checks.
func TestAProgramOpensATicketAndReplies(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	app.WithContext(apitokens.ActingAs(customerAccount(t, app, "ada.lovelace@example.com"), desk.CanRead, desk.CanWrite))

	app.PostJSON("/api/tickets", map[string]any{"subject": "Chain snapped", "message": "short", "priority": "high"}).
		AssertStatus(422).
		AssertJSONValidationErrors(map[string]any{"message": "Tell us what happened, in at least 10 characters."})
	res := app.PostJSON("/api/tickets", map[string]any{"subject": "Chain snapped", "message": "The chain broke on a climb.", "priority": "high"}).
		AssertCreated().AssertJSONPath("data.status", "new")
	id := res.JSON("data.id")

	app.PostJSON(res.JSON("data.links.self").(string)+"/replies", map[string]any{"message": "It is a year old."}).
		AssertCreated().AssertJSONPath("data.from", "customer")
	app.AssertDatabaseHas("replies", map[string]any{"ticket_id": id, "body": "It is a year old."})
}

// Without a token, the API says so in JSON, even to a client that didn't
// ask for JSON (curl, without -H "Accept: application/json").
func TestTheAPIAnswersJSONWithoutAToken(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	app.Get("/api/tickets").AssertUnauthorized().
		AssertHeaderContains("Content-Type", "application/json").
		AssertJSONPath("message", "Unauthenticated.")
	app.WithToken("1|not-a-token").GetJSON("/api/tickets").AssertUnauthorized()
}
