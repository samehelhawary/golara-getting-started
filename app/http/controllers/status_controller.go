package controllers

import (
	"github.com/samehelhawary/golara-framework/bridge"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/desk"
)

// StatusController is the public status page (episode 65): a Bridge page
// that the SSR server renders, so it is there before any JavaScript runs,
// for search engines and link previews too.
type StatusController struct{}

// Show is resources/js/Pages/Status.jsx.
func (StatusController) Show(c *http.Ctx) error {
	s, err := desk.ShopStatus(c, chrono.Now(c))
	if err != nil {
		return err
	}
	return bridge.Render(c, "Status", bridge.Props{"status": s, "shop": desk.ShopName(c)})
}
