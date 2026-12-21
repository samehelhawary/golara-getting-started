package rules

import (
	"errors"

	"github.com/samehelhawary/golara-framework/validation"

	"helpdesk/app/desk"
	"helpdesk/app/models"
)

// Template refuses a saved reply that Katana can't parse, or that fails
// on a sample ticket (episode 70): its message says where, so the manager
// can fix it before an agent meets it.
type Template struct{}

// RuleName names the rule in messages: "body.template".
func (Template) RuleName() string { return "template" }

// Validate renders the body for the sample ticket.
func (Template) Validate(v *validation.Value) error {
	body, _ := v.Value.(string)
	if _, err := desk.RenderReply(v.Context(), &models.SavedReply{Name: "reply", Body: body}, desk.SampleReplyData(v.Context())); err != nil {
		return errors.New(desk.ReplyError(err))
	}
	return nil
}
