package requests

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"
)

// StoreTokenRequest is a token a customer makes on their profile for one
// of their programs (episode 60).
type StoreTokenRequest struct {
	Name    string `json:"token_name"`
	Access  string `json:"access"`  // "read", or "write" (which reads too)
	Expires string `json:"expires"` // days: "30", "90", "365", or "never"
}

// Authorize lets every signed-in user make tokens.
func (r *StoreTokenRequest) Authorize(c *http.Ctx) error { return nil }

// Rules are the checks for each field.
func (r *StoreTokenRequest) Rules() validation.Rules {
	return validation.Rules{
		"token_name": "required|string|max:60",
		"access":     "required|in:read,write",
		"expires":    "required|in:30,90,365,never",
	}
}

// Messages say what to do, in our own words.
func (r *StoreTokenRequest) Messages() map[string]string {
	return map[string]string{
		"token_name.required": "Name the program, so you know the token later.",
		"access.required":     "Choose what the program may do.",
		"expires.required":    "Choose when the token stops working.",
	}
}

var _ validation.RulesProvider = (*StoreTokenRequest)(nil)
