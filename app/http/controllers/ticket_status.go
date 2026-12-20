package controllers

import (
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/validation"
	"github.com/samehelhawary/golara-framework/validation/rule"

	"helpdesk/app/enums"
	"helpdesk/app/models"
)

// TicketStatus changes the status and the agent of a ticket. It only
// saves the model: the TicketObserver writes the history.
type TicketStatus struct{}

// Handle saves the change: PATCH /tickets/{ticket}/status.
func (TicketStatus) Handle(c *http.Ctx) error {
	data, err := validation.ValidateRequest(c, validation.Rules{
		"status":   []any{"required", rule.Enum(enums.Statuses...)},
		"agent_id": []any{"nullable", "integer", "exists:users,id"},
	})
	if err != nil {
		return err
	}
	ctx := c
	ticket, _ := routebind.Get[*models.Ticket](c, "ticket") // found by route model binding
	ticket.Status = enums.Status(c.InputString("status"))
	ticket.AgentID = nil
	if data["agent_id"] != nil && c.InputString("agent_id") != "" {
		id := int64(c.Integer("agent_id"))
		ticket.AgentID = &id
	}
	if err := strata.Save(ctx, ticket); err != nil {
		return err
	}
	return routing.Redirect(c).Route("tickets.show", ticket.ID).Send()
}
