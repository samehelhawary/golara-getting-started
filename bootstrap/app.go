// Package bootstrap configures the application: the source framework's
// bootstrap/app.php. Both the binary (cmd/app) and the tests start from
// App.
package bootstrap

import (
	"github.com/samehelhawary/golara-framework/contrib/apitokens"
	"os"
	"path/filepath"
	"slices"

	"github.com/samehelhawary/golara-framework/config/env"
	"github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/http/middleware"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/schedule"

	"helpdesk/app/example"
	"helpdesk/app/http/controllers"
	appmiddleware "helpdesk/app/http/middleware"
	"helpdesk/app/lang"
	"helpdesk/config"
	"helpdesk/routes"

	// Migrations and seeders register themselves when imported.
	_ "helpdesk/database/migrations"
	_ "helpdesk/database/seeders"
	// The compiled Katana views register themselves when imported.
	_ "helpdesk/resources/views"
)

// App returns the application builder. RunConsole, Create and the
// testing package's NewApp boot it.
func App() *foundation.Builder {
	return foundation.Configure(foundation.UseBasePath(BasePath())).
		WithProviders(Providers()...).
		WithConfig(config.Configure).
		WithRouting(func(r *routing.Router) {
			// For the load balancer (episode 76): outside the web group, so
			// no session, no cookie and no shop; checked every few seconds.
			r.Get("/health", controllers.Health)
			r.Group(routes.Web, routing.Middleware("web"))
			r.Group(routes.API, routing.Prefix("api"), routing.Middleware("api"))
		}).
		WithMiddleware(func(m *foundation.Middleware) {
			// A number for each request: in the X-Request-Id header and on
			// every log line. First, so all the others log with it.
			m.Prepend(middleware.RequestID(middleware.RequestIDOptions{}))
			// When the request came in, for "made in 3.1 ms" at the bottom
			// of the pages (episode 51). Prepended last, so it runs first.
			m.Prepend(appmiddleware.Started)
			// Behind the production proxy (episode 77): the client's address,
			// scheme and host come from its X-Forwarded-* headers. Only the
			// addresses in TRUSTED_PROXIES are believed; none in the dock.
			m.TrustProxies(env.List("TRUSTED_PROXIES", nil)...)
			// During maintenance the servers stay in the load balancer, and
			// visitors see our 503 page (episode 76), with its styles: the
			// app serves /build itself (episode 78).
			m.PreventRequestsDuringMaintenance("/health", "/build/*")
			// Headers that make browsers stricter with our pages.
			m.Append(middleware.SecurityHeaders(middleware.DefaultSecurityHeaders()))
			// Three photos of up to 5 MB each, and the form: more than the
			// 8 MiB a request may have by default.
			m.MaxPostSize(16 << 20)
			m.Alias("area", appmiddleware.InArea)
			m.Alias("role", appmiddleware.HasRole)
			// A Bridge visit that ends at a Katana page loads it in full
			// (episode 63).
			m.WebAppend(appmiddleware.LeaveBridge)
			// The language of each page: English or Arabic (episode 67).
			m.WebAppend(lang.SetLocale)
			// The shop of each request (episode 69). It must run before
			// route model binding, which looks tickets up with the shop's
			// scope: "shop" goes before "bindings" in the priority list.
			m.Alias("shop", func([]string) http.Middleware { return appmiddleware.SetShop })
			m.Priority(slices.Insert(routing.DefaultPriority(), slices.Index(routing.DefaultPriority(), routing.MiddlewareBindings), "shop")...)
			m.WebAppend("shop")
			m.APIAppend("shop")

			// Tell the browser about the CSS and fonts of a page in a
			// header, so it can fetch them before it reads the HTML.
			m.Append(middleware.AddLinkHeadersForPreloadedAssets(0))
		}).
		WithExceptions(func(h *errors.Handler) {
			// No such ticket: a 404 page, not a 500.
			errors.Map(h, func(err *example.NotFoundError) error {
				return errors.HTTP(404, "Not Found").Wrap(err)
			})
			// The API answers in JSON, whatever the request's Accept header
			// says: 401 with a message, not the sign-in page (episode 59).
			http.ShouldRenderJSONWhen(h, func(c *http.Ctx, err error) bool {
				return c.Is("api/*") || c.ExpectsJSON()
			})
		}).
		WithCommands(routes.Commands()...).
		WithCommands(apitokens.Commands()...). // make:tokens-table, tokens:prune
		// Who may listen to the private channels, and /broadcasting/auth.
		WithBroadcasting(routes.Channels).
		WithSchedule(func(s *schedule.Schedule) {
			routes.Schedule(s)
		})
}

// BasePath is the application root: APP_BASE_PATH when set, else the
// nearest directory holding go.mod above the working directory (so
// "go run" and "go test" in any package find it), else the working
// directory (a deployed binary).
func BasePath() string {
	if p := os.Getenv("APP_BASE_PATH"); p != "" {
		return p
	}
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	for dir := wd; ; {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return wd
		}
		dir = parent
	}
}
