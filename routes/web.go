// Package routes registers the application's routes and console
// commands: the source framework's routes/*.php.
package routes

import (
	"io/fs"
	"path/filepath"

	"github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/vite"

	"helpdesk/app/http/controllers"
	"helpdesk/resources/views"
)

// Web registers the web routes: the source framework's routes/web.php.
// They run with the "web" middleware group (sessions, cookies, CSRF).
func Web(r *routing.Router) {
	r.Get("/", func(c *http.Ctx) error {
		return http.RenderView(c, 200, views.Welcome, views.WelcomeData{})
	}).As("home")

	r.Get("/about", func(c *http.Ctx) error {
		return http.RenderView(c, 200, views.About, views.AboutData{})
	}).As("about")

	// The help centre: one address for each article.
	r.Get("/help/{article}", func(c *http.Ctx) error {
		return c.String(200, "The article: "+c.Param("article"))
	}).As("help.show")
	r.RedirectRoute("/faq", "/help/returns")

	r.Group(func(r *routing.Router) {
		r.Get("/", func(c *http.Ctx) error {
			first := routing.URLFor(c).MustRoute("tickets.show", 1048)
			return c.String(200, "All tickets. The first one: "+first)
		}).As("index")

		r.Get("/create", func(c *http.Ctx) error {
			return c.String(200, "Send a ticket")
		}).As("create")

		r.Get("/{ticket}", func(c *http.Ctx) error {
			return c.String(200, "Ticket "+c.Param("ticket"))
		}).WhereNumber("ticket").As("show")
	}, routing.Prefix("tickets"), routing.As("tickets."))

	r.Get("/dashboard", func(c *http.Ctx) error {
		return http.RenderView(c, 200, views.Dashboard, views.DashboardData{})
	}).Middleware("auth", "verified").As("dashboard")

	r.Group(func(r *routing.Router) {
		r.Get("/profile", controllers.ProfileController{}.Edit).As("profile.edit")
		r.Patch("/profile", controllers.ProfileController{}.Update).As("profile.update")
		r.Delete("/profile", controllers.ProfileController{}.Destroy).As("profile.destroy")
	}, routing.Middleware("auth"))

	Auth(r)

	// Every address that no route knows.
	r.Fallback(func(c *http.Ctx) error {
		return c.String(404, "Nothing hangs here. Is the address right?")
	})

	// The frontend assets "npm run build" writes to public/build. In
	// production a web server or CDN usually serves them instead.
	r.WithoutMiddleware("web").Get("/build/{path}", func(c *http.Ctx) error {
		p := c.Param("path")
		if !fs.ValidPath(p) {
			return errors.Abort(404)
		}
		return c.File(filepath.Join(vite.Default().Config().PublicPath, "build", filepath.FromSlash(p)))
	}).Where("path", ".*")
}
