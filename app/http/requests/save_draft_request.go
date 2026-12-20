package requests

import "github.com/samehelhawary/golara-framework/http"

// SaveDraftRequest is a draft of a ticket: every field may still be
// empty. Its rules are in the struct tags; "golara gen rules" turns them
// into code (zz_generated_rules.go).
type SaveDraftRequest struct {
	Subject string `json:"subject" validate:"nullable|string|max:120"`
	Message string `json:"message" validate:"nullable|string|max:5000"`
}

// Authorize lets everybody save a draft.
func (r *SaveDraftRequest) Authorize(c *http.Ctx) error {
	return nil
}
