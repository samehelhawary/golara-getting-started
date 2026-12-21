package requests

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"
	"github.com/samehelhawary/golara-framework/validation/rule"
)

// ImportCustomersRequest is a CSV file of customers: a first line with
// the columns name and email (phone if you like), then one customer a
// line.
type ImportCustomersRequest struct{}

// Authorize lets everybody through: the route is for admins.
func (r *ImportCustomersRequest) Authorize(c *http.Ctx) error {
	return nil
}

// Rules are the checks for each field.
func (r *ImportCustomersRequest) Rules() validation.Rules {
	return validation.Rules{
		"file": []any{"required", rule.File().Extensions("csv", "txt").Max("16mb")},
	}
}

// Messages say what to do, in our own words.
func (r *ImportCustomersRequest) Messages() map[string]string {
	return map[string]string{
		"file.required":   "Choose a CSV file first.",
		"file.extensions": "That isn't a CSV file. Save the sheet as CSV and try again.",
		"file.max":        "A file can be at most 16 MB.",
	}
}
