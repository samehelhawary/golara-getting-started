package requests

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"
)

// StoreReplyRequest is a reply on a ticket, from the customer or an agent,
// with files if they like.
type StoreReplyRequest struct {
	Message string `json:"message"`
}

// Authorize lets everybody through: the route's "can:view,ticket" already
// checked that the ticket is theirs to answer.
func (r *StoreReplyRequest) Authorize(c *http.Ctx) error {
	return nil
}

// Rules are the checks for each field.
func (r *StoreReplyRequest) Rules() validation.Rules {
	return withFiles(validation.Rules{
		"message": "required|string|max:5000",
	})
}

// Messages say what to do, in our own words.
func (r *StoreReplyRequest) Messages() map[string]string {
	return withFileMessages(map[string]string{
		"message.required": "Write a few words first.",
	})
}

var _ validation.RulesProvider = (*StoreReplyRequest)(nil)
