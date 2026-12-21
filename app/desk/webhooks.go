package desk

import (
	"context"

	"github.com/samehelhawary/golara-framework/config"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/support/chrono"
	"github.com/samehelhawary/golara-framework/support/str"

	"helpdesk/app/models"
	"helpdesk/app/webhooks"
)

// WebhookTarget is where the webhooks go and the secret they are signed
// with: services.webhooks in the configuration (WEBHOOK_URL,
// WEBHOOK_SECRET). No address: no webhooks.
func WebhookTarget(ctx context.Context) (url, secret string) {
	cfg := foundation.FromContext(ctx).Config()
	return config.Get[string](cfg, "services.webhooks.url"), config.Get[string](cfg, "services.webhooks.secret")
}

// TicketWebhook is the webhook for what just happened to a ticket, with
// the ticket as it is now. found is false when the ticket is gone.
func TicketWebhook(ctx context.Context, event string, ticketID int64) (w webhooks.TicketEvent, found bool, err error) {
	ticket, found, err := strata.Query[*models.Ticket](ctx).With("customer").Find(ctx, ticketID)
	if err != nil || !found {
		return w, false, err
	}
	page, err := urls(ctx).Route("tickets.show", ticket.ID)
	if err != nil {
		return w, false, err
	}
	return webhooks.TicketEvent{
		ID:         str.UUIDFor(ctx).String(),
		Event:      event,
		OccurredAt: chrono.Now(ctx),
		Ticket: webhooks.Ticket{
			ID: ticket.ID, Subject: ticket.Subject, Status: string(ticket.Status), Priority: string(ticket.Priority),
			CustomerEmail: ticket.Customer.Email, SolvedAt: ticket.SolvedAt, URL: page,
		},
	}, true, nil
}
