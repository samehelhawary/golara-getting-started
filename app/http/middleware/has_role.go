package middleware

import (
	"slices"

	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/http"

	"helpdesk/app/enums"
	"helpdesk/app/models"
)

// HasRole lets in only signed-in users with one of the roles, such as
// Middleware("role:agent,admin"); everyone else gets 403. Put it after
// "auth", which sends guests to the login page.
func HasRole(params []string) http.Middleware {
	if len(params) == 0 {
		panic(`role middleware: name at least one role, such as "role:agent"`)
	}
	roles := make([]enums.Role, len(params))
	for i, p := range params {
		roles[i] = enums.Role(p)
		if !roles[i].Valid() {
			panic("role middleware: no role " + p)
		}
	}
	return func(next http.Handler) http.Handler {
		return func(c *http.Ctx) error {
			user, ok := auth.UserAs[*models.User](c)
			if !ok || user == nil || !slices.Contains(roles, user.Role) {
				return errors.Abort(403)
			}
			return next(c)
		}
	}
}
