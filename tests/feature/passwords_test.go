package feature

import (
	"strings"
	"testing"

	"github.com/samehelhawary/golara-framework/auth/notifications"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/notify"
	gtest "github.com/samehelhawary/golara-framework/testing"
	"golang.org/x/crypto/bcrypt"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
	"helpdesk/database/factories"
)

// A reset link works once.
func TestAResetLinkWorksOnce(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	sent := gtest.FakeNotifications(app)
	user, err := factories.UserFactory.CreateOne(app.Context())
	if err != nil {
		t.Fatal(err)
	}

	app.Post("/forgot-password", map[string]any{"email": user.Email}).
		AssertSessionHas("status", "We have emailed your password reset link.")
	var token string
	notify.AssertSentTo(t, sent, user, func(n notifications.ResetPassword, _ []string) bool {
		token = n.Token
		return true
	})
	app.Get("/reset-password/" + token + "?email=" + user.Email).AssertOk().AssertSee("Choose a new password")

	reset := map[string]any{
		"token": token, "email": user.Email,
		"password": "three green bikes", "password_confirmation": "three green bikes",
	}
	app.Post("/reset-password", reset).AssertRedirect("/login").AssertSessionHasNoErrors()
	app.Post("/login", map[string]any{"email": user.Email, "password": "three green bikes"})
	app.AssertAuthenticated()
	app.Post("/logout", nil)

	// The same link again.
	reset["password"], reset["password_confirmation"] = "something else", "something else"
	app.Post("/reset-password", reset).AssertSessionHasErrors(map[string]string{"email": "This password reset token is invalid."})
}

// A password hashed with fewer rounds than the app uses now is hashed
// again when its owner signs in.
func TestPasswordsAreRehashedAtTheLogin(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), gtest.Config("hashing.bcrypt.rounds", 5))
	ctx := app.Context()
	old, err := bcrypt.GenerateFromPassword([]byte("three green bikes"), 4)
	if err != nil {
		t.Fatal(err)
	}
	// Go writes "$2a$", the source framework "$2y$": the same bcrypt.
	hash := "$2y$" + strings.TrimPrefix(string(old), "$2a$")
	user := &models.User{Name: "Grace Hopper", Email: "grace@example.com", Password: hash}
	if err := strata.Create(ctx, user); err != nil {
		t.Fatal(err)
	}

	app.Post("/login", map[string]any{"email": user.Email, "password": "three green bikes"})
	app.AssertAuthenticated()

	user, err = strata.Query[*models.User](ctx).FindOrFail(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(user.Password, "$2y$05$") {
		t.Errorf("the hash is %.7s..., want it made again with 5 rounds", user.Password)
	}
}
