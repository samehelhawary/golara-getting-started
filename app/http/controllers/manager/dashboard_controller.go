// Package manager holds the controllers of the managers' React pages
// (episode 63). They answer with Bridge pages: a component and its props.
package manager

import (
	"github.com/samehelhawary/golara-framework/bridge"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/cachestore"
	"helpdesk/app/desk"
)

// DashboardController shows the managers' numbers.
type DashboardController struct{}

// Show is the dashboard: resources/js/Pages/Manager/Dashboard.jsx.
func (DashboardController) Show(c *http.Ctx) error {
	d, err := desk.ManagerDashboard(c.Context(), chrono.Now(c.Context()))
	if err != nil {
		return err
	}
	props := bridge.Props{"numbers": d}
	// The hits and misses of our own cache driver, when the default store
	// is one (episode 72).
	if s, err := foundation.FromContext(c.Context()).Cache().Store(); err == nil {
		if counting, ok := cachestore.Of(s); ok {
			props["cache"] = counting.Stats()
		}
	}
	return bridge.Render(c, "Manager/Dashboard", props)
}

// Agents is every agent's work: resources/js/Pages/Manager/Agents.jsx.
func (DashboardController) Agents(c *http.Ctx) error {
	rows, err := desk.AgentRows(c.Context(), chrono.Now(c.Context()))
	if err != nil {
		return err
	}
	return bridge.Render(c, "Manager/Agents", bridge.Props{"agents": rows})
}
