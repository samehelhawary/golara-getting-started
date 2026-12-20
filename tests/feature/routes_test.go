package feature

import (
	"testing"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

func TestTicketAddresses(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	app.Get("/tickets").AssertOk().AssertSee("/tickets/1048")
	app.Get("/tickets/create").AssertOk().AssertSee("Send a ticket")
	app.Get("/tickets/1048").AssertOk().AssertSee("Front wheel arrived bent")
	app.Get("/tickets/hello").AssertNotFound()
	app.Get("/faq").AssertRedirect("/help/returns")
}
