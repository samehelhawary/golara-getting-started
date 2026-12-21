package requests

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"
	"github.com/samehelhawary/golara-framework/validation/rule"

	"helpdesk/app/enums"
	"helpdesk/app/rules"
)

// StoreTicketRequest is what the form for a new ticket sends.
type StoreTicketRequest struct {
	Email    string         `json:"email"`
	Subject  string         `json:"subject"`
	Message  string         `json:"message"`
	Priority enums.Priority `json:"priority"`
}

// Authorize lets everybody send a ticket.
func (r *StoreTicketRequest) Authorize(c *http.Ctx) error {
	return nil
}

// Rules are the checks for each field.
func (r *StoreTicketRequest) Rules() validation.Rules {
	return withFiles(validation.Rules{
		"email":    "required|email|max:255",
		"subject":  []any{"required", "string", "max:120", rules.NotShouting{}},
		"message":  "required|string|min:10|max:5000",
		"priority": []any{"required", rule.Enum(enums.Priorities...)},
	})
}

// Its messages say what to do, in our own words: they are in the language
// files, lang/{en,ar}/validation.json, under "custom" (episode 67).

// The names of the fields in messages are in the language files too:
// "attributes" in lang/ar/validation.json.

var _ validation.RulesProvider = (*StoreTicketRequest)(nil)
