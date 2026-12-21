package feature

import (
	"context"
	"fmt"
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/app/tenant"
	"helpdesk/bootstrap"
	"helpdesk/database/factories"
)

// signIn signs the test in as a new agent: since episode 31 the desk is
// only for signed-in people, and since episode 34 only for agents and
// admins. Every later request of the test carries the user.
func signIn(t *testing.T, app *gtest.App) *models.User {
	t.Helper()
	user, err := factories.UserFactory.CreateOne(app.Context(), "agent")
	if err != nil {
		t.Fatal(err)
	}
	app.ActingAs(user)
	return user
}

// ticketURL is the address of the seeded ticket with this subject. Tests
// look tickets up instead of using their numbers: SQLite, which the tests
// use, starts the numbers at 1, not at 1001.
func ticketURL(t *testing.T, app *gtest.App, subject string) string {
	t.Helper()
	ticket, found, err := strata.Query[*models.Ticket](app.Context()).Where(models.TicketColSubject, subject).First(app.Context())
	if err != nil || !found {
		t.Fatalf("no ticket %q: %v", subject, err)
	}
	return fmt.Sprintf("/tickets/%d", ticket.ID)
}

// newApp is a test application that works for Northlight (episode 69).
// Requests get their shop from the address, as in the browser; the test's
// own context, for calling the app's code and querying, gets it here: like
// a command's, it would otherwise have no shop, and find no ticket.
func newApp(t *testing.T, opts ...gtest.Option) *gtest.App {
	t.Helper()
	app := gtest.NewApp(t, bootstrap.App, opts...)
	app.WithContext(func(ctx context.Context) context.Context { return tenant.With(ctx, tenant.Northlight) })
	return app
}
