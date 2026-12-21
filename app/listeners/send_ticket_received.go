package listeners

import (
	"context"

	"github.com/samehelhawary/golara-framework/mail"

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
	_, err = mail.To(ticket.Customer).Send(ctx, appmail.TicketReceived{
		Number: ticket.ID, Subject: ticket.Subject, Name: ticket.Customer.Name, Due: desk.DueText(ticket), Link: link,
	})
	return err
}
