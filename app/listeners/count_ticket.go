package listeners

import (
	"context"

	"helpdesk/app/desk"
	"helpdesk/app/events"
)

// CountTicket counts new tickets per day and priority, for the Team page.
// Adding one to a number is quick: this listener doesn't need the queue.
type CountTicket struct{}

// Handle counts the ticket.
func (CountTicket) Handle(ctx context.Context, event events.TicketOpened) error {
	ticket, err := desk.FindOpened(ctx, event.TicketID)
	if err != nil || ticket == nil {
		return err
	}
	return desk.CountOpened(ctx, ticket)
}
