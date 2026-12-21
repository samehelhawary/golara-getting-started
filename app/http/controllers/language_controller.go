package controllers

import (
	stdhttp "net/http"
	"slices"
	"time"

	gerrors "github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"

	"helpdesk/app/lang"
)

// SwitchLanguage keeps the language a customer chose in a cookie for a
// year, and takes them back to the page they were on (episode 67):
// GET /language/ar.
type SwitchLanguage struct{}

// Handle sets the cookie.
func (SwitchLanguage) Handle(c *http.Ctx) error {
	locale := c.Param("locale")
	if !slices.Contains(lang.Supported, locale) {
		return gerrors.Abort(404)
	}
	c.SetCookie(&stdhttp.Cookie{Name: lang.Cookie, Value: locale, Path: "/", MaxAge: int((365 * 24 * time.Hour).Seconds()), HttpOnly: true, SameSite: stdhttp.SameSiteLaxMode})
	return routing.Redirect(c).Back("/").Send()
}
