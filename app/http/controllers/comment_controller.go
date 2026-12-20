package controllers

import (
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/validation"

	"helpdesk/app/models"
)

// CommentController adds internal notes. The same note box is on tickets
// and on customers: each action finds its parent, and the rest is shared.
type CommentController struct{}

// OnTicket adds a note to a ticket.
func (CommentController) OnTicket(c *http.Ctx) error {
	ticket, _ := routebind.Get[*models.Ticket](c, "ticket") // found by route model binding
	return addComment(c, models.TicketRel.Comments, ticket, "tickets.show", ticket.ID)
}

// OnCustomer adds a note to a customer.
func (CommentController) OnCustomer(c *http.Ctx) error {
	customer, err := strata.FindOrFail[*models.Customer](c, c.Param("customer"))
	if err != nil {
		return err
	}
	return addComment(c, models.CustomerRel.Comments, customer, "customers.show", customer.ID)
}

// addComment saves the note through the parent's comments relation, which
// fills in commentable_type and commentable_id, and goes back.
func addComment[P any](c *http.Ctx, rel *strata.Relation[P, *models.Comment], parent P, route string, id int64) error {
	if _, err := validation.ValidateRequest(c, validation.Rules{"body": "required|string|max:2000"}); err != nil {
		return err
	}
	if _, err := rel.Create(c, parent, map[string]any{models.CommentColBody: c.InputString("body")}); err != nil {
		return err
	}
	return routing.Redirect(c).Route(route, id).Send()
}
