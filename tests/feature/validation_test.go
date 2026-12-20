package feature

import (
	"testing"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

func TestAWrongFormComesBackWithMessages(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	app.From("/tickets/create").
		Post("/tickets", map[string]any{"email": "ada@example.com", "subject": "WHEEL IS BENT", "message": "Help!", "priority": "urgent"}).
		AssertRedirect("/tickets/create").
		AssertInvalid(map[string]any{
			"subject": "Please write the subject without capitals only. We read every ticket.",
			"message": "Tell us what happened, in at least 10 characters.",
		}).
		AssertValid("priority")

	// Nothing is lost: the page shows the messages and what was typed.
	app.Get("/tickets/create").
		AssertSee("Tell us what happened, in at least 10 characters.").
		AssertSee("WHEEL IS BENT", "Help!")
}

func TestShortWordsInCapitalsAreFine(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	app.Post("/tickets", map[string]any{"email": "ada@example.com", "subject": "SOS: bent wheel", "message": "It came bent today.", "priority": "urgent"}).
		AssertSessionHasNoErrors()
}
