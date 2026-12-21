package controllers

import (
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	gevents "github.com/samehelhawary/golara-framework/events"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/validation"

	"helpdesk/app/desk"
	"helpdesk/app/events"
	"helpdesk/app/http/requests"
	"helpdesk/app/models"
)

// ReplyController adds replies to a ticket.
type ReplyController struct{ Controller }

// Store adds a reply, and its files: POST /tickets/1048/replies. The
// route's "can:view,ticket" let in the customer of the ticket and the team.
func (ReplyController) Store(c *http.Ctx) error {
	ticket, _ := routebind.Get[*models.Ticket](c, "ticket")
	req, err := validation.Validated[requests.StoreReplyRequest](c)
	if err != nil {
		return err
	}
	user, err := currentUser(c)
	if err != nil {
		return err
	}
	reply := &models.Reply{TicketID: ticket.ID, Body: req.Message}
	if user.IsStaff() {
		reply.UserID = &user.ID // a customer's reply has no user: it's the ticket's customer
	}
	if err := strata.Save(c, reply); err != nil {
		return err
	}
	if _, err := desk.Attach(c, ticket, reply, c.FormFiles("files")); err != nil {
		return err
	}
	// Every page open on this ticket shows the message at once (episode 55).
	if err := gevents.Dispatch(c, events.ReplyPosted{TicketID: ticket.ID, ReplyID: reply.ID}); err != nil {
		return err
	}
	// The customer answered: their agent hears it, in the bell and by mail.
	// The reply is saved already, so if that fails the customer still sees
	// success (or they would send it again); the error goes to the log.
	if !user.IsStaff() && ticket.AgentID != nil {
		if err := desk.TellAgent(c, ticket, reply); err != nil {
			foundation.FromContext(c).Report(c, err)
		}
	}
	return routing.Redirect(c).Route("tickets.show", ticket.ID).With("status", "Your reply is on the ticket.").Send()
}
