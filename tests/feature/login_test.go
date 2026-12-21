package feature

import (
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
	"helpdesk/database/factories"
)

// Guests may send a ticket, but the desk sends them to the login page.
func TestTheDeskIsForSignedInPeople(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")

	app.Get("/tickets/create").AssertOk()
	app.Get("/tickets").AssertRedirect("/login")
	app.Get(ticketURL(t, app, "Front wheel arrived bent")).AssertRedirect("/login")
	app.Get("/tickets/bin").AssertRedirect("/login")
	app.GetJSON("/tickets").AssertUnauthorized()
}

// After the login, the user lands on the page they asked for first, and
// the desk says when they signed in before.
func TestTheLoginRemembersTheLastOne(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	ctx := app.Context()
	user, err := factories.UserFactory.CreateOne(ctx, "agent")
	if err != nil {
		t.Fatal(err)
	}

	// The first sign-in.
	app.TravelTo(time.Date(2026, 12, 20, 16, 2, 0, 0, time.UTC))
	app.Get("/tickets").AssertRedirect("/login")
	app.Post("/login", map[string]any{"email": user.Email, "password": "password"}).
		AssertRedirect("/tickets") // the intended page
	app.Get("/tickets").AssertOk().AssertSee(user.Name, "First sign-in")
	app.Post("/logout", nil).AssertRedirect("/")

	// The next day.
	app.TravelTo(time.Date(2026, 12, 21, 9, 30, 0, 0, time.UTC))
	app.Post("/login", map[string]any{"email": user.Email, "password": "password"})
	app.Get("/tickets").AssertOk().AssertSeeInOrder("Last signed in", "Sun 20 Dec, 16:02")

	user, err = strata.Query[*models.User](ctx).FindOrFail(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := user.LastLoginAt.UTC().Format("2006-01-02 15:04"); got != "2026-12-21 09:30" {
		t.Errorf("last_login_at is %s, want 2026-12-21 09:30", got)
	}
}
