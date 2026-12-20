package feature

import (
	"fmt"
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
)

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
