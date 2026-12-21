package middleware

import (
	"strings"

	"github.com/samehelhawary/golara-framework/bridge"
	"github.com/samehelhawary/golara-framework/http"
)

// LeaveBridge loads the Katana pages in full when a Bridge visit arrives
// at one, such as the sign-in page after the session ran out. The Bridge
// pages are under /manager, and the status page (episode 65).
func LeaveBridge(next http.Handler) http.Handler {
	return func(c *http.Ctx) error {
		if c.Method() != "GET" || !bridge.IsBridge(c) || isBridgePage(c.Path()) {
			return next(c)
		}
		// Keep the flashed messages for the request that follows.
		if s := c.Session(); s != nil {
			s.Reflash()
		}
		return bridge.Location(c, c.FullURL())
	}
}

// isBridgePage reports whether the path, without its leading slash, is one
// of the React pages.
func isBridgePage(path string) bool {
	return path == "manager" || strings.HasPrefix(path, "manager/") || path == "status"
}
