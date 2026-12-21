// Package routes registers the application's routes and console
// commands: the source framework's routes/*.php.
package routes

import (
	"github.com/samehelhawary/golara-framework/jsonschema"
	"io/fs"
	"path/filepath"

	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	"github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/vite"

	"helpdesk/app/help"
	"helpdesk/app/http/controllers"
	"helpdesk/app/models"
	"helpdesk/app/webhooks"
	"helpdesk/resources/views"
)

// Web registers the web routes: the source framework's routes/web.php.
// They run with the "web" middleware group (sessions, cookies, CSRF).
func Web(r *routing.Router) {
	Manager(r)
	r.Get("/", func(c *http.Ctx) error {
		articles, err := help.List(c)
		if err != nil {
			return err
		}
		return http.RenderView(c, 200, views.Welcome, views.WelcomeData{Articles: articles})
	}).As("home")

	// The language of the customer pages (episode 67).
	r.Get("/language/{locale}", controllers.SwitchLanguage{}.Handle).As("language")

	r.Get("/about", func(c *http.Ctx) error {
		return http.RenderView(c, 200, views.About, views.AboutData{})
	}).As("about")

	// The help centre: one address for each article.
	r.Get("/help/{article}", controllers.ShowArticle{}.Handle).As("help.show")

	// The JSON Schema of Porter's webhooks, for whoever receives them
	// (episode 62): generated from app/webhooks by golara gen schemas.
	r.Get("/webhooks/schema.json", func(c *http.Ctx) error {
		return c.JSON(200, jsonschema.MustFromStruct[webhooks.TicketEvent]().ToSchema())
	}).As("webhooks.schema")
	r.RedirectRoute("/faq", "/help/returns")

	// Every route with {ticket} receives the ticket, or answers 404.
	routebind.Model[*models.Ticket](r, "ticket")

	// Customers open tickets without an account: the form, the draft and
	// sending it.
	r.Resource("tickets", controllers.TicketController{}).Only("create", "store").
		MiddlewareFor("store", "throttle:tickets")
	r.Post("/tickets/draft", controllers.TicketController{}.SaveDraft).As("tickets.draft")
	// A customer without an account follows their ticket with the link they
	// got after sending it. "signed" answers 403 to a changed or old link.
	r.Get("/tickets/{ticket}/follow", controllers.TicketController{}.Follow).
		Middleware("signed").As("tickets.follow")

	// The other five ticket pages are the desk: index, show, edit, update and
	// destroy (to the bin). Only signed-in people get in; "auth" sends
	// everyone else to the login page.
	r.Resource("tickets", controllers.TicketController{}).Except("create", "store", "show").
		Middleware("auth", "verified", "role:agent,admin", "area:desk")

	// One ticket: the team, and the customer it belongs to. The policy
	// decides (app/policies/ticket_policy.go).
	r.Resource("tickets", controllers.TicketController{}).Only("show").
		Middleware("auth", "verified", "can:view,ticket")

	// Replies, from the customer of the ticket or the team, and their files.
	// A file has no address of its own: its ticket's policy decides.
	routebind.Model[*models.Attachment](r, "attachment")
	routebind.Model[*models.Refund](r, "refund")
	r.Post("/tickets/{ticket}/replies", controllers.ReplyController{}.Store).
		Middleware("auth", "verified", "can:view,ticket").As("tickets.replies.store")
	r.Get("/attachments/{attachment}", controllers.AttachmentController{}.Show).
		Middleware("auth", "verified").As("attachments.show")
	r.Delete("/attachments/{attachment}", controllers.AttachmentController{}.Destroy).
		Middleware("auth", "verified").As("attachments.destroy")

	r.Group(func(r *routing.Router) {
		r.Get("/export", controllers.ExportTickets{}.Handle).Middleware("password.confirm").As("export") // every ticket at once: the password again first
		r.Get("/bin", controllers.BinController{}.Index).As("bin")
		r.Get("/numbers", controllers.DeskNumbers{}.Handle).As("numbers")                            // server-sent events, episode 53
		r.Post("/{ticket}/restore", controllers.BinController{}.Restore).WithTrashed().As("restore") // the ticket is in the bin
		r.Patch("/{ticket}/status", controllers.TicketStatus{}.Handle).As("status")
		r.Get("/{ticket}/pdf", controllers.TicketPDF{}.HandleHandler()).As("pdf") // weasyprint, episode 50; the printer from the container, episode 66
		r.Get("/{ticket}/row", controllers.TicketRow{}.Handle).As("row")          // one row of the list, episode 54
		r.Post("/{ticket}/take", controllers.TakeTicket{}.Handle).As("take")      // one agent wins, episode 52
		r.Post("/{ticket}/tags", controllers.TicketTags{}.Handle).As("tags")
		r.Post("/{ticket}/comments", controllers.CommentController{}.OnTicket).As("comments")
		r.Post("/{ticket}/refunds", controllers.RefundController{}.Store).As("refunds") // a workflow, episode 57
	}, routing.Prefix("tickets"), routing.As("tickets."), routing.Middleware("auth", "verified", "role:agent,admin", "area:desk"))

	r.Group(func(r *routing.Router) {
		r.Get("/{customer}", controllers.CustomerController{}.Show).WhereNumber("customer").As("show")
		r.Post("/{customer}/comments", controllers.CommentController{}.OnCustomer).WhereNumber("customer").As("comments")
	}, routing.Prefix("customers"), routing.As("customers."), routing.Middleware("auth", "verified", "role:agent,admin", "area:desk"))

	// A refund waits for a manager (episode 57); the agent may withdraw it.
	r.Group(func(r *routing.Router) {
		r.Post("/{refund}/approve", controllers.RefundController{}.Approve).Middleware("role:admin").As("approve")
		r.Post("/{refund}/decline", controllers.RefundController{}.Decline).Middleware("role:admin").As("decline")
		r.Post("/{refund}/withdraw", controllers.RefundController{}.Withdraw).As("withdraw")
	}, routing.Prefix("refunds"), routing.As("refunds."), routing.Middleware("auth", "verified", "role:agent,admin", "area:desk"))

	// Admins bring customers in from a CSV file; the worker imports it a
	// part at a time, and the page shows how far it is.
	r.Group(func(r *routing.Router) {
		r.Get("/import", controllers.CustomerImportController{}.Create).As("import")
		r.Post("/import", controllers.CustomerImportController{}.Store).As("import.store")
		r.Get("/imports/{batch}", controllers.CustomerImportController{}.Show).As("imports.show")
		r.Post("/imports/{batch}/stop", controllers.CustomerImportController{}.Stop).As("imports.stop")
	}, routing.Prefix("customers"), routing.As("customers."), routing.Middleware("auth", "verified", "role:admin", "area:desk"))

	// The bell: news for the team about their tickets. Opening one marks
	// it read.
	r.Group(func(r *routing.Router) {
		r.Get("/", controllers.NotificationController{}.Index).As("index")
		r.Get("/{id}", controllers.NotificationController{}.Open).WhereUUID("id").As("open")
		r.Post("/read", controllers.NotificationController{}.ReadAll).As("read")
	}, routing.Prefix("notifications"), routing.As("notifications."), routing.Middleware("auth", "verified", "role:agent,admin", "area:desk"))

	// Everyone's home after signing in: a page for each role.
	r.Get("/dashboard", controllers.DashboardController{}.Show).Middleware("auth", "verified").As("dashboard")

	r.Group(func(r *routing.Router) {
		r.Get("/profile", controllers.ProfileController{}.Edit).As("profile.edit")
		r.Patch("/profile", controllers.ProfileController{}.Update).As("profile.update")
		r.Delete("/profile", controllers.ProfileController{}.Destroy).As("profile.destroy")
		r.Post("/profile/avatar", controllers.ProfileController{}.UpdateAvatar).As("profile.avatar.update")
		r.Put("/profile/chat", controllers.ProfileController{}.UpdateChat).Middleware("role:agent,admin").As("profile.chat.update")
		r.Delete("/profile/avatar", controllers.ProfileController{}.DestroyAvatar).As("profile.avatar.destroy")
		// Tokens for the customer's own programs (episode 60).
		r.Post("/profile/tokens", controllers.TokenController{}.Store).As("profile.tokens.store")
		r.Delete("/profile/tokens/{id}", controllers.TokenController{}.Destroy).WhereNumber("id").As("profile.tokens.destroy")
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
