package api

import (
	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/contrib/apitokens"
	"github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"

	"helpdesk/app/desk"
	"helpdesk/app/http/requests"
)

// TokenController gives a program a token for its customer: the
// customer's email and password, and a name for the program. Customers
// also make tokens on their profile (episode 60).
type TokenController struct{}

// Store answers {"token": "3|..."}: POST /api/tokens.
func (TokenController) Store(c *http.Ctx) error {
	req, err := validation.Validated[requests.ApiTokenRequest](c)
	if err != nil {
		return err
	}
	g, err := auth.GuardFor(c, "tokens")
	if err != nil {
		return err
	}
	creds := auth.Credentials{"email": req.Email, "password": req.Password}
	user, err := g.Provider().RetrieveByCredentials(c, creds)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.Abort(422, "The email or the password is wrong.")
	}
	if ok, err := g.Provider().ValidateCredentials(c, user, creds); err != nil || !ok {
		return errors.Abort(422, "The email or the password is wrong.")
	}
	// Only the hash of the token is kept: this is the one time it's shown.
	// The password gives the program everything the customer may do with
	// their tickets; tokens with less are made on the profile (episode 60).
	nt, err := apitokens.CreateToken(c, user, req.DeviceName, desk.Abilities(true), apitokens.CreateOptions{})
	if err != nil {
		return err
	}
	return c.JSON(201, map[string]any{"token": nt.PlainText})
}

// Destroy revokes the token the request came with: DELETE
// /api/tokens/current. 204.
func (TokenController) Destroy(c *http.Ctx) error {
	if _, err := apitokens.RevokeCurrentToken(c); err != nil {
		return err
	}
	return c.NoContent(204)
}
