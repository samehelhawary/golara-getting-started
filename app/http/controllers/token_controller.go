package controllers

import (
	"strconv"

	"github.com/samehelhawary/golara-framework/contrib/apitokens"
	"github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/support/chrono"
	"github.com/samehelhawary/golara-framework/validation"

	"helpdesk/app/desk"
	"helpdesk/app/http/requests"
)

// TokenController lets customers make and revoke API tokens for their own
// programs, on their profile (episode 60).
type TokenController struct{ Controller }

// Store makes a token: POST /profile/tokens. The plain token is shown on
// the next page, once: only its hash is kept.
func (TokenController) Store(c *http.Ctx) error {
	u, err := currentUser(c)
	if err != nil {
		return err
	}
	req, err := validation.Validated[requests.StoreTokenRequest](c)
	if err != nil {
		return err
	}
	opts := apitokens.CreateOptions{}
	if d := desk.TokenLifetimes[req.Expires]; d > 0 {
		opts.ExpiresAt = chrono.Now(c).Add(d)
	}
	nt, err := apitokens.CreateToken(c, u, req.Name, desk.Abilities(req.Access == "write"), opts)
	if err != nil {
		return err
	}
	return routing.Redirect(c).Route("profile.edit").WithFragment("tokens").
		With("token", nt.PlainText).
		With("status", "The token for "+req.Name+" is ready. Copy it now: it is shown only this once.").
		Send()
}

// Destroy revokes a token: DELETE /profile/tokens/{id}. Programs using it
// get 401 from the next request on. Only among the user's own tokens:
// Revoke itself deletes any number it is given.
func (TokenController) Destroy(c *http.Ctx) error {
	u, err := currentUser(c)
	if err != nil {
		return err
	}
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	token, err := desk.TokenOf(c, u, id)
	if err != nil {
		return err
	}
	if token == nil {
		return errors.Abort(404)
	}
	if _, err := apitokens.Revoke(c, token.ID); err != nil {
		return err
	}
	return routing.Redirect(c).Route("profile.edit").WithFragment("tokens").
		With("status", "The token is revoked.").Send()
}
