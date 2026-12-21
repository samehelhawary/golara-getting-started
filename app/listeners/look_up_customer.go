package listeners

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/queue"

	"helpdesk/app/desk"
	"helpdesk/app/events"
	"helpdesk/app/models"
)

// LookUpCustomer asks the company directory about a new ticket's customer,
// once (episode 61): their company and time zone.
type LookUpCustomer struct{}

// ShouldQueue: the directory is called by the worker, never while someone
// waits for a page.
func (LookUpCustomer) ShouldQueue() {}

// Options: the client retries a few times within seconds; when the
// directory stays down, the job tries again later: in 1, 5 and 30 minutes.
func (LookUpCustomer) Options() queue.Options {
	return queue.Options{Tries: 4, Backoff: []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute}}
}

// Handle looks the customer up, unless that was done before.
func (LookUpCustomer) Handle(ctx context.Context, event events.TicketOpened) error {
	ticket, found, err := strata.Query[*models.Ticket](ctx).With("customer").Find(ctx, event.TicketID)
	if err != nil || !found || ticket.Customer == nil || ticket.Customer.LookedUpAt != nil {
		return err
	}
	return desk.FillIn(ctx, ticket.Customer)
}
