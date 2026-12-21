package requests

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"
)

// ApiTokenRequest asks for an API token.
type ApiTokenRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"` // what the token is for: "my shop", "phone"
}

// Authorize lets anybody ask: the password decides.
func (r *ApiTokenRequest) Authorize(c *http.Ctx) error { return nil }

// Rules are the checks for each field.
func (r *ApiTokenRequest) Rules() validation.Rules {
	return validation.Rules{
		"email":       "required|email",
		"password":    "required|string",
		"device_name": "required|string|max:60",
	}
}

var _ validation.RulesProvider = (*ApiTokenRequest)(nil)
