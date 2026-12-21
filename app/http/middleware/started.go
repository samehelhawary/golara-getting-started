package middleware

import (
	"time"

	"github.com/samehelhawary/golara-framework/http"
)

// startedKey is where Started keeps the time on the request.
type startedKey struct{}

// Started notes when the request came in, so a page can say how long it
// took to make (episode 51). It runs first, before every other
// middleware.
func Started(next http.Handler) http.Handler {
	return func(c *http.Ctx) error {
		c.Set(startedKey{}, time.Now())
		return next(c)
	}
}

// Took returns how long the request has taken so far; ok is false when
// Started didn't run.
func Took(c *http.Ctx) (d time.Duration, ok bool) {
	v, _ := c.Get(startedKey{})
	t, ok := v.(time.Time)
	if !ok {
		return 0, false
	}
	return time.Since(t), true
}
