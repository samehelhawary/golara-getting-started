package requests

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"
	"github.com/samehelhawary/golara-framework/validation/rule"
)

// UpdateAvatarRequest is a new photo for the profile: any photo of up to
// 10 MB, at least as big as the avatar it becomes.
type UpdateAvatarRequest struct{}

// Authorize lets everybody through: the route is for signed-in users, and
// it changes only their own photo.
func (r *UpdateAvatarRequest) Authorize(c *http.Ctx) error {
	return nil
}

// Rules are the checks for each field.
func (r *UpdateAvatarRequest) Rules() validation.Rules {
	return validation.Rules{
		"avatar": []any{"required", rule.ImageFile().Max("10mb").Dimensions(rule.Dimensions().MinWidth(96).MinHeight(96))},
	}
}

// Messages say what to do, in our own words.
func (r *UpdateAvatarRequest) Messages() map[string]string {
	return map[string]string{
		"avatar.required":   "Choose a photo first.",
		"avatar.image":      "That isn't a photo. Choose a JPG, PNG, GIF or WebP.",
		"avatar.max":        "A photo can be at most 10 MB.",
		"avatar.dimensions": "The photo needs at least 96 by 96 pixels.",
	}
}
