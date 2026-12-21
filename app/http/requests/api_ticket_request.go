package requests

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"
	"github.com/samehelhawary/golara-framework/validation/rule"

	"helpdesk/app/enums"
	"helpdesk/app/rules"
)

// ApiTicketRequest is a ticket a customer's program opens: like the form,
// without the email (the token says who it is) and without files.
type ApiTicketRequest struct {
	Subject  string         `json:"subject"`
	Message  string         `json:"message"`
	Priority enums.Priority `json:"priority"`
}

// Authorize lets every token owner open tickets.
func (r *ApiTicketRequest) Authorize(c *http.Ctx) error { return nil }

// Rules are the checks for each field: the form's.
func (r *ApiTicketRequest) Rules() validation.Rules {
	return validation.Rules{
		"subject":  []any{"required", "string", "max:120", rules.NotShouting{}},
		"message":  "required|string|min:10|max:5000",
		"priority": []any{"required", rule.Enum(enums.Priorities...)},
	}
}

// Its messages are the form's, from the language files: the same mistakes
// read the same (episode 67).

var _ validation.RulesProvider = (*ApiTicketRequest)(nil)
