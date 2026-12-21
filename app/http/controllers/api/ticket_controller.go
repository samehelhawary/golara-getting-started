package api

import (
	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/auth/gate"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/errors"
	gevents "github.com/samehelhawary/golara-framework/events"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"

	"helpdesk/app/desk"
	"helpdesk/app/events"
	"helpdesk/app/http/requests"
	"helpdesk/app/http/resources"
	"helpdesk/app/models"
)

// TicketController is the customers' API: their tickets and the
// conversation on each, for their own programs (episode 59).
type TicketController struct{}

// Index lists the customer's tickets, newest first, 20 a page:
// GET /api/tickets?page=2.
func (TicketController) Index(c *http.Ctx) error {
	me, _ := auth.UserAs[*models.User](c)
	page, err := strata.Query[*models.Ticket](c).
		WhereIn(models.TicketColCustomerID, strata.Query[*models.Customer](c).Select(models.CustomerColID).Where(models.CustomerColUserID, me.ID)).
		WithCount("replies").
		OrderByDesc(models.TicketColID).
		Paginate(c, 20, 0)
	if err != nil {
		return err
	}
	return resources.TicketResource.Paginate(page).Respond(c)
}

// Show is one ticket with its conversation: GET /api/tickets/1457.
func (TicketController) Show(c *http.Ctx) error {
	ticket, err := own(c)
	if err != nil {
		return err
	}
	err = strata.Load(c, ticket, models.TicketRel.Replies.
		Constrain(func(q *strata.Q[*models.Reply]) { q.OrderBy(models.ReplyColID) }).
		With(models.ReplyRel.User))
	if err != nil {
		return err
	}
	return resources.TicketResource.Make(ticket).Respond(c)
}

// Store opens a ticket for the customer: POST /api/tickets. 201, with the
// ticket.
func (TicketController) Store(c *http.Ctx) error {
	me, _ := auth.UserAs[*models.User](c)
	req, err := validation.Validated[requests.ApiTicketRequest](c)
	if err != nil {
		return err
	}
	ticket, err := desk.OpenTicket(c, desk.NewTicket{Email: me.Email, Subject: req.Subject, Message: req.Message, Priority: req.Priority})
	if err != nil {
		return err
	}
	return resources.TicketResource.Make(ticket).Respond(c)
}

// Reply adds the customer's message: POST /api/tickets/1457/replies. 201,
// with the message.
func (TicketController) Reply(c *http.Ctx) error {
	ticket, err := own(c)
	if err != nil {
		return err
	}
	req, err := validation.Validated[requests.StoreReplyRequest](c)
	if err != nil {
		return err
	}
	reply := &models.Reply{TicketID: ticket.ID, Body: req.Message}
	if err := strata.Save(c, reply); err != nil {
		return err
	}
	// As on the site: open pages show it, and the agent hears of it.
	if err := gevents.Dispatch(c, events.ReplyPosted{TicketID: ticket.ID, ReplyID: reply.ID}); err != nil {
		return err
	}
	if err := desk.TellAgent(c, ticket, reply); err != nil {
		foundation.FromContext(c).Report(c, err)
	}
	return resources.ReplyResource.Make(reply).Respond(c)
}

// own finds the route's ticket among the customer's. Someone else's
// ticket is "not found", as one that doesn't exist: the API doesn't say
// which numbers are taken.
func own(c *http.Ctx) (*models.Ticket, error) {
	ticket, found, err := strata.Query[*models.Ticket](c).Find(c, c.Param("id"))
	if err != nil {
		return nil, err
	}
	if !found || gate.Denies(c, "view", ticket) {
		return nil, errors.Abort(404)
	}
	return ticket, nil
}
