package listeners

import (
	"context"

	"github.com/samehelhawary/golara-framework/bus"

	"helpdesk/app/desk"
	"helpdesk/app/events"
	"helpdesk/app/jobs"
)

// WebhookOpened tells other programs a ticket arrived (episode 62).
type WebhookOpened struct{}

// Handle queues the webhook, with the ticket as it is now.
func (WebhookOpened) Handle(ctx context.Context, event events.TicketOpened) error {
	return queueWebhook(ctx, "ticket.opened", event.TicketID)
}

// WebhookSolved tells other programs a ticket was solved.
type WebhookSolved struct{}

// Handle queues the webhook, with the ticket as it is now.
func (WebhookSolved) Handle(ctx context.Context, event events.TicketSolved) error {
	return queueWebhook(ctx, "ticket.solved", event.TicketID)
}

func queueWebhook(ctx context.Context, event string, ticketID int64) error {
	if url, _ := desk.WebhookTarget(ctx); url == "" {
		return nil
	}
	w, found, err := desk.TicketWebhook(ctx, event, ticketID)
	if err != nil || !found {
		return err
	}
	return bus.Dispatch(ctx, jobs.SendWebhook{Webhook: w})
}
