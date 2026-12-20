package requests

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"
	"github.com/samehelhawary/golara-framework/validation/rule"

	"helpdesk/app/enums"
	"helpdesk/app/rules"
)

// UpdateTicketRequest is what the edit form of a ticket sends.
type UpdateTicketRequest struct {
	Subject  string         `json:"subject"`
	Priority enums.Priority `json:"priority"`
}

// Authorize lets the team edit tickets (chapter 5 asks who is signed in).
func (r *UpdateTicketRequest) Authorize(c *http.Ctx) error { return nil }

// Rules are the same checks as for a new ticket.
func (r *UpdateTicketRequest) Rules() validation.Rules {
	return validation.Rules{
		"subject":  []any{"required", "string", "max:120", rules.NotShouting{}},
		"priority": []any{"required", rule.Enum(enums.Priorities...)},
	}
}

// Messages say what to do.
func (r *UpdateTicketRequest) Messages() map[string]string {
	return map[string]string{
		"subject.required": "A ticket needs a subject.",
		"priority.in":      "Choose one of the four.",
	}
}

var _ validation.RulesProvider = (*UpdateTicketRequest)(nil)
