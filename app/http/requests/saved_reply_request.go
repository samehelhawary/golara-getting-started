package requests

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"

	"helpdesk/app/rules"
)

// SavedReplyRequest is a saved reply a manager writes (episode 70).
type SavedReplyRequest struct {
	Name string `json:"name"`
	Body string `json:"body"`
}

// Authorize: the routes let only admins in.
func (r *SavedReplyRequest) Authorize(c *http.Ctx) error { return nil }

// Rules: a name, and a body that works as a template.
func (r *SavedReplyRequest) Rules() validation.Rules {
	return validation.Rules{
		"name": []any{"required", "string", "max:60"},
		"body": []any{"required", "string", "max:4000", rules.Template{}},
	}
}

// Messages say what to do.
func (r *SavedReplyRequest) Messages() map[string]string {
	return map[string]string{
		"name.required": "Name the reply, such as Photos, please.",
		"body.required": "Write the reply.",
		"body.max":      "A reply is at most :max characters.",
	}
}

var _ validation.RulesProvider = (*SavedReplyRequest)(nil)
