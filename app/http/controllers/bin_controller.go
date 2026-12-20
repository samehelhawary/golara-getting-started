package controllers

import (
	"fmt"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"

	"helpdesk/app/desk"
	"helpdesk/app/models"
	"helpdesk/resources/views"
)

// BinController shows the bin and takes tickets out of it
// (TicketController.Destroy puts them in). A ticket in the bin is
// soft deleted: its deleted_at is set, and every Strata query leaves it out.
type BinController struct{}

// Index lists the bin, the most recently deleted first.
func (BinController) Index(c *http.Ctx) error {
	// Simple pagination: no count query, only "is there a next page?".
	page, err := strata.Query[*models.Ticket](c).
		OnlyTrashed().
		With(models.TicketRel.Customer).
		OrderByDesc(models.TicketColDeletedAt).
		OrderByDesc(models.TicketColID).
		SimplePaginate(c, desk.PerPage, 0)
	if err != nil {
		return err
	}
	return http.RenderView(c, 200, views.TicketsBin, views.TicketsBinData{Page: page})
}

// Restore takes a ticket out of the bin: POST /tickets/{ticket}/restore.
func (BinController) Restore(c *http.Ctx) error {
	ticket, _ := routebind.Get[*models.Ticket](c, "ticket")
	if err := strata.Restore(c, ticket); err != nil {
		return err
	}
	return routing.Redirect(c).Route("tickets.show", ticket.ID).
		With("status", fmt.Sprintf("Ticket %d is back.", ticket.ID)).Send()
}
