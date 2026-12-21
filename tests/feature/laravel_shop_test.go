package feature

import (
	"os"
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/app/tenant"
)

// The web shop, a Laravel application, queues App\Jobs\ForwardQuestion on
// the queue it shares with Porter (episode 78). testdata holds the payload
// as the shop pushes it: Laravel's envelope, and the job serialized by
// PHP's serialize(). Porter's worker runs it and a ticket opens.
func TestAQuestionFromTheLaravelShopOpensATicket(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	payload, err := os.ReadFile("testdata/laravel-forward-question.json")
	if err != nil {
		t.Fatal(err)
	}
	conn, err := app.Queue().Connection("database")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.PushRaw(app.Context(), payload, "", 0); err != nil {
		t.Fatal(err)
	}
	work(t, app)

	ctx := tenant.With(app.Context(), tenant.Northlight)
	ticket, found, err := strata.Query[*models.Ticket](ctx).
		Where(models.TicketColSubject, "Order NB-10482").With("customer", "replies").First(ctx)
	if err != nil || !found {
		t.Fatalf("no ticket for the shop's question: %v", err)
	}
	if ticket.Customer.Email != "ada.lovelace@example.com" || ticket.ShopID != tenant.Northlight {
		t.Errorf("customer %q, shop %d", ticket.Customer.Email, ticket.ShopID)
	}
	if len(ticket.Replies) != 1 || ticket.Replies[0].Body != `My order shows "packed" for 5 days. Can you check where it is?` {
		t.Errorf("replies %+v", ticket.Replies)
	}
}
