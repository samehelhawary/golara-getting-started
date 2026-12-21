package controllers

import (
	"context"

	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/concurrency"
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
		// Four independent questions, asked at the same time: the page
		// waits for the slowest, not for all four in a row.
		now := chrono.Now(c)
		team, today, numbers, loads, err := concurrency.Run4(c,
			// The team: everybody who works on the desk.
			func(ctx context.Context) ([]*models.User, error) {
				return strata.Query[*models.User](ctx).
					WhereIn(models.UserColRole, []any{enums.RoleAgent, enums.RoleAdmin}).
					OrderBy(models.UserColName).Get(ctx)
			},
			// Today's new tickets, which listeners.CountTicket counts.
			func(ctx context.Context) (desk.Opened, error) { return desk.OpenedOn(ctx, now.Format("2006-01-02")) },
			// Open and late on the whole desk.
			func(ctx context.Context) (desk.Numbers, error) { return desk.CachedNumbers(ctx, now) },
			// Each agent's open and late tickets.
			func(ctx context.Context) (map[int64]desk.Load, error) { return desk.Workload(ctx, now) },
		)
		if err != nil {
			return err
		}
		return http.RenderView(c, 200, views.Team, views.TeamData{Team: team, Today: today, Numbers: numbers, Loads: loads})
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
