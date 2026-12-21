package controllers

import (
	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"

	"helpdesk/app/desk"
	"helpdesk/app/models"
)

// TakeTicket gives a ticket nobody has to the agent who clicks first:
// POST /tickets/1086/take.
type TakeTicket struct{}

// Handle takes the ticket, or says who was faster.
func (TakeTicket) Handle(c *http.Ctx) error {
	ticket, _ := routebind.Get[*models.Ticket](c, "ticket")
	me, _ := auth.UserAs[*models.User](c)
	won, holder, err := desk.Take(c, ticket.ID, me)
	if err != nil {
		return err
	}
	status := "It's yours."
	if !won {
		status = holder + " took it first."
	}
	return routing.Redirect(c).Route("tickets.show", ticket.ID).With("status", status).Send()
}
