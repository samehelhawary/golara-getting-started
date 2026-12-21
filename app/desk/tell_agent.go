package desk

import (
	"context"

	"github.com/samehelhawary/golara-framework/config"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/notify"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/support/str"

	"helpdesk/app/models"
	"helpdesk/app/notifications"
	"helpdesk/app/notifications/chat"
)

// TellAgent tells the ticket's agent that the customer answered, in the
// bell and by mail. The link in it is the ticket's address in this
// request's application. A ticket without an agent tells nobody: the team sees
// it in the list.
func TellAgent(c *http.Ctx, ticket *models.Ticket, reply *models.Reply) error {
	if ticket.AgentID == nil {
		return nil
	}
	err := strata.Load(c, ticket, models.TicketRel.Agent, models.TicketRel.Customer)
	if err != nil {
		return err
	}
	link, err := routing.URLFor(c).Route("tickets.show", ticket.ID)
	if err != nil {
		return err
	}
	return notify.Send(c, ticket.Agent, notifications.CustomerReplied{
		Ticket: ticket.ID, Subject: ticket.Subject, Customer: ticket.Customer.Name,
		Excerpt: str.Limit(reply.Body, 120), Link: link,
	})
}

// TellTheRoom posts a new urgent ticket in the team's chat room, the
// webhook in services.chat.webhook (CHAT_WEBHOOK_URL). Without one,
// nothing is posted. The ticket's customer must be loaded.
func TellTheRoom(ctx context.Context, ticket *models.Ticket) error {
	room := config.Get[string](foundation.FromContext(ctx).Config(), "services.chat.webhook")
	if room == "" {
		return nil
	}
	link, err := urls(ctx).Route("tickets.show", ticket.ID)
	if err != nil {
		return err
	}
	return notify.Route(chat.Name, room).Notify(ctx, notifications.UrgentTicket{
		Ticket: ticket.ID, Subject: ticket.Subject, Customer: ticket.Customer.Name, Due: DueText(ticket), Link: link,
	})
}
