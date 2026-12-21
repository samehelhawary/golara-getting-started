package listeners

import (
	"context"

	"github.com/samehelhawary/golara-framework/mail"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"helpdesk/app/desk"
	"helpdesk/app/events"
	appmail "helpdesk/app/mail"
)

// SendTicketReceived mails the customer that their ticket came in, with
// the link to follow it.
type SendTicketReceived struct{}

// ShouldQueue: the worker sends it, so nobody waits for the mail server.
func (SendTicketReceived) ShouldQueue() {}

// Handle sends the mail.
func (SendTicketReceived) Handle(ctx context.Context, event events.TicketOpened) error {
	ticket, err := desk.FindOpened(ctx, event.TicketID)
	if err != nil || ticket == nil {
		return err
	}
	link, err := desk.FollowLink(ctx, ticket.ID)
	if err != nil {
		return err
	}
	// Our own span (episode 76): the mail, in the job's trace, so the
	// trace of a new ticket shows how long the mail server took.
	ctx, span := otel.Tracer("helpdesk").Start(ctx, "mail TicketReceived",
		trace.WithAttributes(attribute.Int64("ticket.id", ticket.ID)))
	defer span.End()
	_, err = mail.To(ticket.Customer).Send(ctx, appmail.TicketReceived{
		Number: ticket.ID, Subject: ticket.Subject, Name: ticket.Customer.Name, Due: desk.DueText(ticket), Link: link,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "the mail was not sent")
	}
	return err
}
