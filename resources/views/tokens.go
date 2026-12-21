package views

import (
	"slices"

	"github.com/samehelhawary/golara-framework/contrib/apitokens"
	"github.com/samehelhawary/golara-framework/katana"
	"github.com/samehelhawary/golara-framework/support/chrono"
)

// tokenAccess is what a token may do, in words (episode 60).
func tokenAccess(t *apitokens.Token) string {
	if slices.Contains(t.Abilities, "*") || slices.Contains(t.Abilities, "tickets:write") {
		return "Read and write"
	}
	return "Read only"
}

// tokenKind is the badge's look: an expired token is "late".
func tokenKind(w *katana.Writer, t *apitokens.Token) string {
	if t.Expired(chrono.Now(w.Context())) {
		return "late"
	}
	return ""
}

// tokenUse says when the token was last used.
func tokenUse(w *katana.Writer, t *apitokens.Token) string {
	if t.LastUsedAt == nil {
		return "Never used"
	}
	return "Last used " + ago(w, *t.LastUsedAt)
}

// tokenExpiry says when the token stops working.
func tokenExpiry(w *katana.Writer, t *apitokens.Token) string {
	switch {
	case t.ExpiresAt == nil:
		return "Never expires"
	case t.Expired(chrono.Now(w.Context())):
		return "Expired " + ago(w, *t.ExpiresAt)
	default:
		return "Works until " + t.ExpiresAt.Format("2 Jan 2006")
	}
}
