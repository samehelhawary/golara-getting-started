package routes

import (
	"github.com/samehelhawary/golara-framework/routing"

	"helpdesk/app/http/controllers/manager"
	"helpdesk/app/http/middleware"
)

// Manager registers the managers' React pages (episode 63), next to the
// Katana pages. Only they run the Bridge middleware.
func Manager(r *routing.Router) {
	r.Group(func(r *routing.Router) {
		r.Get("/", manager.DashboardController{}.Show).As("dashboard")
		r.Get("/agents", manager.DashboardController{}.Agents).As("agents")
		r.Get("/rules", manager.RulesController{}.Edit).As("rules")
		r.Put("/rules", manager.RulesController{}.Update).As("rules.update")
		r.Post("/holidays", manager.RulesController{}.StoreHoliday).As("holidays.store")
		r.Delete("/holidays/{holiday}", manager.RulesController{}.DestroyHoliday).As("holidays.destroy")
	}, routing.Prefix("manager"), routing.As("manager."),
		routing.Middleware("auth", "verified", "role:admin", "area:manager", middleware.HandleBridgeRequests))
}
