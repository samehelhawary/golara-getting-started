package desk

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/strata"
	gevents "github.com/samehelhawary/golara-framework/events"
	"github.com/samehelhawary/golara-framework/support/chrono"
	"github.com/samehelhawary/golara-framework/support/str"

	"helpdesk/app/enums"
	"helpdesk/app/events"
	"helpdesk/app/models"
)

// NewTicket is what a customer sends.
type NewTicket struct {
	Email    string
	Subject  string
	Message  string // the first reply; empty: none
	Priority enums.Priority
	Due      time.Time // empty: worked out from the priority, from now
}

// OpenTicket saves the customer, if they are new, the ticket and its first
// message, which ticket.Replies holds then. All happen, or none: a ticket
// never loses its customer, and a failed ticket leaves no customer behind.
// Then it tells the app: events.TicketOpened.
func OpenTicket(ctx context.Context, t NewTicket) (*models.Ticket, error) {
	conn, err := database.ManagerFrom(ctx).Connection()
	if err != nil {
		return nil, err
	}
	ticket := &models.Ticket{Subject: t.Subject, Priority: t.Priority, DueAt: t.Due}
	if t.Due.IsZero() {
		rules, err := Policy(ctx)
		if err != nil {
			return nil, err
		}
		if err := ticket.ScheduleFrom(rules, chrono.Now(ctx)); err != nil {
			return nil, err
		}
	}
	err = conn.Transaction(ctx, func(ctx context.Context) error {
		customer, err := strata.Query[*models.Customer](ctx).FirstOrCreate(ctx,
			map[string]any{models.CustomerColEmail: t.Email},
			map[string]any{models.CustomerColName: nameFrom(t.Email)})
		if err != nil {
			return err
		}
		ticket.CustomerID, ticket.Customer = customer.ID, customer
		if err := strata.Save(ctx, ticket); err != nil {
			return err
		}
		// The mail, the chat room and the count listen. They hear it
		// after the commit (TicketOpened.ShouldDispatchAfterCommit).
		if err := gevents.Dispatch(ctx, events.TicketOpened{TicketID: ticket.ID, ShopID: ticket.ShopID}); err != nil {
			return err
		}
		if t.Message == "" {
			return nil
		}
		first := &models.Reply{TicketID: ticket.ID, Body: t.Message}
		ticket.Replies = []*models.Reply{first}
		return strata.Save(ctx, first)
	})
	return ticket, err
}

// nameFrom guesses a name from an email address until the customer has an
// account: "ada.lovelace@example.com" becomes "Ada Lovelace".
func nameFrom(email string) string {
	return str.Of(email).Before("@").Replace(".", " ").Replace("_", " ").Squish().Title().String()
}
