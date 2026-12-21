package routes

import (
	"github.com/samehelhawary/golara-framework/bridge"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"

	"helpdesk/app/http/controllers"
	"helpdesk/app/http/controllers/manager"
	"helpdesk/app/http/middleware"
)

// Manager registers the React pages: the managers' (episode 63), next to
// the Katana pages, and the public status page (episode 65). Only they
// run the Bridge middleware.
func Manager(r *routing.Router) {
	r.Get("/status", controllers.StatusController{}.Show).Middleware(middleware.HandleBridgeRequests).As("status")

	r.Group(func(r *routing.Router) {
		r.Get("/", manager.DashboardController{}.Show).As("dashboard")
		r.Get("/agents", manager.DashboardController{}.Agents).As("agents")
		r.Put("/agents/{user}/suggestions", manager.FeaturesController{}.Agent).As("agents.suggestions") // episode 68
		r.Post("/agents/suggestions", manager.FeaturesController{}.Desk).As("agents.suggestions.desk")
		r.Get("/replies", manager.SavedRepliesController{}.Index).As("replies") // episode 70
		r.Post("/replies", manager.SavedRepliesController{}.Store).As("replies.store")
		r.Post("/replies/preview", manager.SavedRepliesController{}.Preview).As("replies.preview")
		r.Put("/replies/{reply}", manager.SavedRepliesController{}.Update).As("replies.update")
		r.Delete("/replies/{reply}", manager.SavedRepliesController{}.Destroy).As("replies.destroy")
		r.Get("/rules", manager.RulesController{}.Edit).As("rules")
		r.Put("/rules", manager.RulesController{}.Update).As("rules.update")
		r.Post("/holidays", manager.RulesController{}.StoreHoliday).As("holidays.store")
		r.Delete("/holidays/{holiday}", manager.RulesController{}.DestroyHoliday).As("holidays.destroy")
	}, routing.Prefix("manager"), routing.As("manager."),
		routing.Middleware("auth", "verified", "role:admin", "area:manager", middleware.HandleBridgeRequests, withoutSSR))
}

// withoutSSR leaves the managers' pages to the browser: they are private,
// so no search engine reads them, and the client renders them as fast.
func withoutSSR(next http.Handler) http.Handler {
	return func(c *http.Ctx) error {
		bridge.WithoutSSR(c)
		return next(c)
	}
}
