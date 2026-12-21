package controllers

import (
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	"github.com/samehelhawary/golara-framework/http"

	"helpdesk/app/models"
	"helpdesk/resources/views"
)

// TicketRow is one row of the ticket list, on its own: GET
// /tickets/1456/row. The tickets page asks for it when the WebSocket server
// says a ticket came in (episode 54); the event itself carries only the
// number, and this request carries the agent's session.
type TicketRow struct{}

// Handle renders the row.
func (TicketRow) Handle(c *http.Ctx) error {
	ticket, _ := routebind.Get[*models.Ticket](c, "ticket")
	if err := strata.Load(c, ticket, models.TicketRel.Customer, models.TicketRel.Agent); err != nil {
		return err
	}
	return http.RenderView(c, 200, views.TicketsRow, views.TicketsRowData{Ticket: ticket})
}
