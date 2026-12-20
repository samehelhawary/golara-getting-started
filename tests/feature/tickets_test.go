package feature

import (
	"testing"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

func TestTheFormAnswersWithYourOwnWords(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	app.Get("/tickets/create?subject=Flat+tyre").AssertOk().AssertSeeHTML(`value="Flat tyre"`)

	form := map[string]any{"email": "ada@example.com", "subject": "Flat tyre", "message": "It happened on the way to work.", "priority": "urgent"}
	app.Post("/tickets", form).
		AssertRedirect("/tickets/create").
		AssertSessionHas("status").
		AssertCookie("priority", "urgent")
	app.PostJSON("/tickets", form).AssertCreated().AssertJSONPath("subject", "Flat tyre")

	form["priority"] = "asap"
	app.PostJSON("/tickets", form).AssertStatus(422).AssertJSONPath("errors.priority.0", "Choose one of the four.")
}
