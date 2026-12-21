package feature

import (
	"fmt"
	"testing"
	"time"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/database/factories"
)

// Five wrong passwords, and the sixth try has to wait, even with the
// right one. A minute later it works.
func TestTheSixthWrongPasswordHasToWait(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	user, err := factories.UserFactory.CreateOne(app.Context(), "agent")
	if err != nil {
		t.Fatal(err)
	}
	app.FreezeTime()

	for range 5 {
		app.Post("/login", map[string]any{"email": user.Email, "password": "not it"}).
			AssertSessionHasErrors(map[string]any{"email": "These credentials do not match our records."})
	}
	app.Post("/login", map[string]any{"email": user.Email, "password": "password"}).
		AssertSessionHasErrors(map[string]any{"email": "Too many login attempts. Please try again in 60 seconds."})
	app.AssertGuest()

	app.Travel(time.Minute)
	app.Post("/login", map[string]any{"email": user.Email, "password": "password"}).AssertRedirect("/dashboard")
	app.AssertAuthenticatedAs(user)
}

// One computer trying a few passwords on many addresses stops at twenty.
func TestOneAddressCannotGuessForEveryone(t *testing.T) {
	// A failed login always takes 200 ms (the timebox), so its timing
	// doesn't tell whether an address exists. 21 of them don't need it.
	app := newApp(t, gtest.RefreshDatabase(), gtest.Config("auth.timebox_duration", 1))
	app.FreezeTime()
	for i := range 20 {
		app.Post("/login", map[string]any{"email": fmt.Sprintf("guess%d@example.com", i), "password": "not it"}).
			AssertSessionHasErrors(map[string]any{"email": "These credentials do not match our records."})
	}
	app.Post("/login", map[string]any{"email": "someone.else@example.com", "password": "not it"}).
		AssertSessionHasErrors(map[string]any{"email": "Too many login attempts. Please try again in 60 seconds."})
}

// Three new tickets a minute; the fourth gets the "slow down" page.
func TestNewTicketsAreLimited(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	// A frozen clock: on a busy computer a second can pass between the
	// requests, and the wait is 59 seconds, not 60 (episode 74).
	app.FreezeTime()
	send := func(n int) *gtest.Response {
		return app.Post("/tickets", map[string]any{
			"email": "busy@example.com", "subject": fmt.Sprintf("Question %d", n), "priority": "low",
			"message": "Just one more question about my bike.",
		})
	}
	for n := range 3 {
		send(n).AssertSessionHasNoErrors().AssertRedirect()
	}
	send(4).AssertStatus(429).AssertHeader("Retry-After", "60").AssertSee("That was a lot at once")
	app.AssertDatabaseCount("tickets", 3)
}

// Signing up is limited by address too.
func TestSignUpsAreLimited(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	for n := range 4 {
		r := app.Post("/register", map[string]any{
			"name": "Mallory", "email": fmt.Sprintf("mallory%d@example.com", n),
			"password": "a long bike ride", "password_confirmation": "a long bike ride",
		})
		app.Post("/logout", nil)
		if n < 3 {
			r.AssertRedirect("/verify-email")
		} else {
			r.AssertStatus(429)
		}
	}
}
