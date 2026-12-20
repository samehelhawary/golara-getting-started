package middleware

import (
	"github.com/samehelhawary/golara-framework/ctxdata"
	"github.com/samehelhawary/golara-framework/http"
)

// InArea writes the area of the app, such as "desk", on every log line of
// the request. Use it with a parameter: Middleware("area:desk").
func InArea(params []string) http.Middleware {
	if len(params) != 1 {
		panic(`area middleware: write one area, such as "area:desk"`)
	}
	area := params[0]
	return func(next http.Handler) http.Handler {
		return func(c *http.Ctx) error {
			c.R = c.R.WithContext(ctxdata.Add(c.R.Context(), "area", area))
			return next(c)
		}
	}
}
