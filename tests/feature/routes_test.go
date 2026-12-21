package feature

import (
	"testing"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

func TestTicketAddresses(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder")

	app.Get("/tickets").AssertOk().AssertSee(ticketURL(t, app, "Front wheel arrived bent"))
	app.Get("/tickets/create").AssertOk().AssertSee("Send a ticket")
	app.Get(ticketURL(t, app, "Front wheel arrived bent")).AssertOk().AssertSee("Front wheel arrived bent")
	app.Get("/tickets/hello").AssertNotFound()
	app.Get("/faq").AssertRedirect("/help/returns")
}
