package requests

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"
)

// StoreRefundRequest is an agent asking to give a customer money back.
type StoreRefundRequest struct {
	Amount string `json:"amount"` // euros, "45" or "45.50"
	Reason string `json:"reason"`
}

// Authorize lets the route decide: only the team reaches it.
func (r *StoreRefundRequest) Authorize(c *http.Ctx) error {
	return nil
}

// Rules are the checks for each field.
func (r *StoreRefundRequest) Rules() validation.Rules {
	return validation.Rules{
		"amount": "required|numeric|decimal:0,2|between:1,2000",
		"reason": "required|string|max:500",
	}
}

// Messages say what to do, in our own words.
func (r *StoreRefundRequest) Messages() map[string]string {
	return map[string]string{
		"amount.required": "How much goes back to the customer?",
		"amount.decimal":  "Euros and cents, like 45.50.",
		"amount.between":  "Between 1 € and 2000 €. More than that needs a phone call.",
		"reason.required": "Say why, for the manager.",
	}
}

var _ validation.RulesProvider = (*StoreRefundRequest)(nil)
