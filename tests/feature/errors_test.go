package feature

import (
	"testing"

	"github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

func TestFriendlyErrorPages(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(),
		gtest.Config("app.debug", false), // as in production
		gtest.Builder(func(b *foundation.Builder) {
			b.WithRouting(func(r *routing.Router) {
				r.Get("/boom", func(c *http.Ctx) error {
					return errors.New("the database password is hunter2")
				})
			})
		}))

	app.Get("/no-such-page").AssertNotFound().AssertSee("Nothing hangs here")
	app.Get("/tickets/7").AssertNotFound().AssertSee("Nothing hangs here")

	res := app.Get("/boom").AssertInternalServerError().
		AssertSee("Something went wrong on our side").
		AssertDontSee("hunter2")
	res.AssertSee(res.Header().Get("X-Request-Id")) // the number to quote

	// Programs still get JSON.
	app.GetJSON("/tickets/7").AssertNotFound().AssertExactJSON(map[string]any{"message": "No query results for model [Ticket] 7"})
}
