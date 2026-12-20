package controllers

import (
	"fmt"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"

	"helpdesk/app/models"
	"helpdesk/resources/views"
)

// BinController moves tickets to the bin and back. A ticket in the bin is
// soft deleted: its deleted_at is set, and every Strata query leaves it out.
type BinController struct{}

// Store moves a ticket to the bin: DELETE /tickets/{ticket}.
func (BinController) Store(c *http.Ctx) error {
	ticket, err := strata.FindOrFail[*models.Ticket](c.Context(), c.Param("ticket"))
	if err != nil {
		return err
	}
	if err := strata.Delete(c.Context(), ticket); err != nil {
		return err
	}
	return routing.Redirect(c).Route("tickets.index").
		With("status", fmt.Sprintf("Ticket %d is in the bin. It stays there for %d days.", ticket.ID, models.BinDays)).Send()
}

// Index lists the bin, the most recently deleted first.
func (BinController) Index(c *http.Ctx) error {
	tickets, err := strata.Query[*models.Ticket](c.Context()).
		OnlyTrashed().
		With(models.TicketRel.Customer).
		OrderByDesc(models.TicketColDeletedAt).
		Get(c.Context())
	if err != nil {
		return err
	}
	return http.RenderView(c, 200, views.TicketsBin, views.TicketsBinData{Tickets: tickets})
}

// Restore takes a ticket out of the bin: POST /tickets/{ticket}/restore.
func (BinController) Restore(c *http.Ctx) error {
	ticket, err := strata.Query[*models.Ticket](c.Context()).OnlyTrashed().FindOrFail(c.Context(), c.Param("ticket"))
	if err != nil {
		return err
	}
	if err := strata.Restore(c.Context(), ticket); err != nil {
		return err
	}
	return routing.Redirect(c).Route("tickets.show", ticket.ID).
		With("status", fmt.Sprintf("Ticket %d is back.", ticket.ID)).Send()
}
