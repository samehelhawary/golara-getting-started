package controllers

import (
	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/desk"
	"helpdesk/app/enums"
	"helpdesk/app/models"
	"helpdesk/resources/views"
)

// DashboardController is everyone's home page after signing in: one
// address, /dashboard, and a page for each role.
type DashboardController struct{}

// Show handles GET /dashboard.
func (DashboardController) Show(c *http.Ctx) error {
	user, _ := auth.UserAs[*models.User](c) // "auth" let only users in
	switch user.Role {
	case enums.RoleAdmin:
		// The team: everybody who works on the desk.
		team, err := strata.Query[*models.User](c).
			WhereIn(models.UserColRole, []any{enums.RoleAgent, enums.RoleAdmin}).
			OrderBy(models.UserColName).Get(c)
		if err != nil {
			return err
		}
		// Today's new tickets, which listeners.CountTicket counts.
		today, err := desk.OpenedOn(c, chrono.Now(c).Format("2006-01-02"))
		if err != nil {
			return err
		}
		return http.RenderView(c, 200, views.Team, views.TeamData{Team: team, Today: today})
	case enums.RoleAgent:
		// The desk itself.
		return TicketController{}.Index(c)
	default:
		// A customer's own tickets: those of the customer their account
		// belongs to.
		tickets, err := strata.Query[*models.Ticket](c).
			WhereHas(models.TicketRel.Customer, func(q *strata.Q[*models.Customer]) {
				q.Where(models.CustomerColUserID, user.ID)
			}).
			OrderByDesc(models.TicketColID).Get(c)
		if err != nil {
			return err
		}
		return http.RenderView(c, 200, views.MyTickets, views.MyTicketsData{Tickets: tickets})
	}
}
