package controllers

import (
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/http"

	"helpdesk/app/models"
	"helpdesk/resources/views"
)

// CustomerController shows the people who write to the shop.
type CustomerController struct{}

// Show is a customer with their tickets and the team's notes.
func (CustomerController) Show(c *http.Ctx) error {
	customer, err := strata.Query[*models.Customer](c).
		With(
			models.CustomerRel.User, // for the photo
			models.CustomerRel.Tickets.Constrain(func(q *strata.Q[*models.Ticket]) { q.Latest() }),
			models.CustomerRel.Comments.Constrain(func(q *strata.Q[*models.Comment]) { q.OrderBy(models.CommentColID) }).
				With(models.CommentRel.User),
		).
		FindOrFail(c, c.Param("customer"))
	if err != nil {
		return err
	}
	return http.RenderView(c, 200, views.CustomersShow, views.CustomersShowData{Customer: customer})
}
