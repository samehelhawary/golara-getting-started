package middleware

import (
	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/bridge"
	"github.com/samehelhawary/golara-framework/http"

	"helpdesk/app/models"
)

// HandleBridgeRequests is the middleware of the managers' React pages
// (episode 63): it speaks the Golara Bridge protocol and shares the props
// every page gets.
func HandleBridgeRequests(next http.Handler) http.Handler {
	return bridge.Middleware(func(c *http.Ctx) error {
		bridge.Share(c, bridge.Props{
			// Only what the layout shows: never the whole user.
			"auth": func(c *http.Ctx) any {
				u, ok := auth.UserAs[*models.User](c)
				if !ok || u == nil {
					return map[string]any{"user": nil}
				}
				bg, fg := models.AvatarColours(u.Name)
				return map[string]any{"user": map[string]any{
					"name": u.Name, "photo": u.AvatarURL(),
					"initials": models.Initials(u.Name), "colours": []string{bg, fg},
				}}
			},
			// The message a redirect flashed, such as "Saved." (episode 64).
			"status": func(c *http.Ctx) any {
				if s := c.Session(); s != nil {
					if v, ok := s.Get("status"); ok {
						return v
					}
				}
				return nil
			},
		})
		return next(c)
	})
}
