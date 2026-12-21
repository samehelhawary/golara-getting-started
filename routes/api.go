package routes

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"

	"helpdesk/app/http/controllers/api"
)

// API registers the API routes: the source framework's routes/api.php.
// They are served under /api with the "api" middleware group (stateless:
// no sessions or CSRF).
func API(r *routing.Router) {
	r.Get("/ping", func(c *http.Ctx) error {
		return c.JSON(200, map[string]any{"pong": true})
	}).As("api.ping")

	// A token for a program, for the customer's email and password; five
	// tries a minute, as passwords are guessed here (episode 59).
	r.Post("/tokens", api.TokenController{}.Store).Middleware("throttle:5,1").As("api.tokens.store")

	// The customer's tickets, for a request with a token: Authorization:
	// Bearer <token>. {id}, not {ticket}: the web routes bind {ticket} to
	// any ticket, and the API looks only among the customer's own.
	// What a token may do (episode 60): reading needs tickets:read, and
	// writing tickets:write. A token without it gets 403.
	r.Group(func(r *routing.Router) {
		r.Get("/tickets", api.TicketController{}.Index).Middleware("abilities:tickets:read").As("index")
		r.Post("/tickets", api.TicketController{}.Store).Middleware("abilities:tickets:write").As("store")
		r.Get("/tickets/{id}", api.TicketController{}.Show).WhereNumber("id").Middleware("abilities:tickets:read").As("show")
		r.Post("/tickets/{id}/replies", api.TicketController{}.Reply).WhereNumber("id").Middleware("abilities:tickets:write").As("replies")
	}, routing.As("api.tickets."), routing.Middleware("auth:tokens"))

	// A program that is done revokes its own token.
	r.Delete("/tokens/current", api.TokenController{}.Destroy).Middleware("auth:tokens").As("api.tokens.destroy")
}
