package feature

import (
	"testing"
	"time"

	gauth "github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/auth/notifications"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/notify"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
)

// A new account becomes a customer only after the link in the mail.
func TestSignUpAndConfirm(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	sent := gtest.FakeNotifications(app)

	// Ada wrote to the shop before, without an account.
	app.Post("/register", map[string]any{
		"name": "Ada Lovelace", "email": "ada.lovelace@example.com",
		"password": "a long bike ride", "password_confirmation": "a long bike ride",
	}).AssertRedirect("/verify-email")
	app.Get("/verify-email").AssertOk().AssertSee("Check your mail", "ada.lovelace@example.com")

	ctx := app.Context()
	user, err := strata.Query[*models.User](ctx).Where(models.UserColEmail, "ada.lovelace@example.com").FirstOrFail(ctx)
	if err != nil {
		t.Fatal(err)
	}
	notify.AssertSentTo[notifications.VerifyEmail](t, sent, user)

	// Not yet: the desk wants a confirmed address, and Ada isn't linked.
	app.Get("/tickets").AssertRedirect("/verify-email")
	app.AssertDatabaseHas("customers", map[string]any{"email": "ada.lovelace@example.com", "user_id": nil})

	link, err := app.URL().For(nil).TemporarySignedRoute("verification.verify", time.Now().Add(time.Hour),
		map[string]any{"id": user.ID, "hash": gauth.EmailHash(user.Email)})
	if err != nil {
		t.Fatal(err)
	}
	app.Get(link).AssertRedirect("/tickets/create")
	app.AssertDatabaseHas("customers", map[string]any{"email": "ada.lovelace@example.com", "user_id": user.ID}).
		AssertDatabaseCount("customers", 5) // the same customer, not a new one
}

// A changed link is refused.
func TestATamperedLinkIsRefused(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	user := signIn(t, app)
	link, err := app.URL().For(nil).TemporarySignedRoute("verification.verify", time.Now().Add(time.Hour),
		map[string]any{"id": user.ID, "hash": gauth.EmailHash(user.Email)})
	if err != nil {
		t.Fatal(err)
	}
	app.Get(link + "x").AssertForbidden()
}
