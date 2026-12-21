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

// Messages say what to do, in our own words.
func (r *StoreTicketRequest) Messages() map[string]string {
	return withFileMessages(map[string]string{
		"email.required":    "Tell us where to send the answer.",
		"email.email":       "This doesn't look like an email address.",
		"subject.required":  "Tell us in a few words what it is about.",
		"message.required":  "Tell us what happened.",
		"message.min":       "Tell us what happened, in at least 10 characters.",
		"priority.required": "Choose how urgent it is.",
		"priority.in":       "Choose one of the four.",
	})
}

// Attributes are the names of the fields in messages.
func (r *StoreTicketRequest) Attributes() map[string]string {
	return map[string]string{"subject": "subject", "message": "message"}
}

var _ validation.RulesProvider = (*StoreTicketRequest)(nil)
