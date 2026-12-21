package desk

import (
	"context"
	"slices"
	"time"

	"github.com/samehelhawary/golara-framework/contrib/apitokens"

	"helpdesk/app/models"
)

// What a token may do with the customer's tickets (episode 60).
const (
	CanRead  = "tickets:read"
	CanWrite = "tickets:write"
)

// Abilities turns the profile's choice into a token's abilities. Writing
// includes reading: a program that opens tickets wants to see them too.
func Abilities(write bool) []string {
	if write {
		return []string{CanRead, CanWrite}
	}
	return []string{CanRead}
}

// TokenLifetimes are the choices for how long a token works; 0 is never.
var TokenLifetimes = map[string]time.Duration{
	"30":    30 * 24 * time.Hour,
	"90":    90 * 24 * time.Hour,
	"365":   365 * 24 * time.Hour,
	"never": 0,
}

// TokenOf finds one of the user's own tokens by its number; nil when the
// number is someone else's, or nobody's.
func TokenOf(ctx context.Context, user *models.User, id int64) (*apitokens.Token, error) {
	tokens, err := apitokens.TokensOf(ctx, user)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(tokens, func(t *apitokens.Token) bool { return t.ID == id })
	if i < 0 {
		return nil, nil
	}
	return tokens[i], nil
}
