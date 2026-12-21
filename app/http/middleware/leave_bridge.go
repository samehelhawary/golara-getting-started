package middleware

import (
	"strings"

	"github.com/samehelhawary/golara-framework/bridge"
	"github.com/samehelhawary/golara-framework/http"
)

// LeaveBridge loads the Katana pages in full when a Bridge visit arrives
// at one, such as the sign-in page after the session ran out. The Bridge
// pages are under /manager.
func LeaveBridge(next http.Handler) http.Handler {
	return func(c *http.Ctx) error {
		path := c.Path() // without the leading slash
		if c.Method() != "GET" || !bridge.IsBridge(c) || path == "manager" || strings.HasPrefix(path, "manager/") {
			return next(c)
		}
		// Keep the flashed messages for the request that follows.
		if s := c.Session(); s != nil {
			s.Reflash()
		}
		return bridge.Location(c, c.FullURL())
	}
}
