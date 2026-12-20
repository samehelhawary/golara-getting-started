// Package routes registers the application's routes and console
// commands: the source framework's routes/*.php.
package routes

import (
	"io/fs"
	"path/filepath"

	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	"github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/vite"

	"helpdesk/app/http/controllers"
	"helpdesk/app/models"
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
	r.Get("/help/{article}", controllers.ShowArticle{}.Handle).As("help.show")
	r.RedirectRoute("/faq", "/help/returns")

	// Every route with {ticket} receives the ticket, or answers 404.
	routebind.Model[*models.Ticket](r, "ticket")

	// The seven ticket pages: index, create, store, show, edit, update and
	// destroy (to the bin).
	r.Resource("tickets", controllers.TicketController{}).Middleware("area:desk")

	r.Group(func(r *routing.Router) {
		r.Post("/draft", controllers.TicketController{}.SaveDraft).As("draft")
		r.Get("/export", controllers.ExportTickets{}.Handle).As("export")
		r.Get("/bin", controllers.BinController{}.Index).As("bin")
		r.Post("/{ticket}/restore", controllers.BinController{}.Restore).WithTrashed().As("restore") // the ticket is in the bin
		r.Patch("/{ticket}/status", controllers.TicketStatus{}.Handle).As("status")
		r.Post("/{ticket}/tags", controllers.TicketTags{}.Handle).As("tags")
		r.Post("/{ticket}/comments", controllers.CommentController{}.OnTicket).As("comments")
	}, routing.Prefix("tickets"), routing.As("tickets."), routing.Middleware("area:desk"))

	r.Group(func(r *routing.Router) {
		r.Get("/{customer}", controllers.CustomerController{}.Show).WhereNumber("customer").As("show")
		r.Post("/{customer}/comments", controllers.CommentController{}.OnCustomer).WhereNumber("customer").As("comments")
	}, routing.Prefix("customers"), routing.As("customers."), routing.Middleware("area:desk"))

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
		return errors.Abort(404)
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
