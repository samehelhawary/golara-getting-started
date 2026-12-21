package requests

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"
)

// UpdateChatRequest is an agent's own room in the chat tool: the address
// of its incoming webhook, or nothing to stop the messages.
type UpdateChatRequest struct {
	ChatWebhookURL string `json:"chat_webhook_url"`
}

// Authorize lets everybody through: the route is for the team, and it
// changes only their own room.
func (r *UpdateChatRequest) Authorize(c *http.Ctx) error {
	return nil
}

// Rules are the checks for each field.
func (r *UpdateChatRequest) Rules() validation.Rules {
	return validation.Rules{
		"chat_webhook_url": "nullable|url:http,https|max:255",
	}
}

// Messages say what to do, in our own words.
func (r *UpdateChatRequest) Messages() map[string]string {
	return map[string]string{
		"chat_webhook_url.url": "Paste the whole address, starting with https://",
		"chat_webhook_url.max": "That address is too long for a webhook.",
	}
}
