package desk

import (
	"context"
	"strconv"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/mail"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/enums"
	appmail "helpdesk/app/mail"
	"helpdesk/app/models"
	"helpdesk/app/tenant"
)

// SendDigests queues every agent's morning mail: their open tickets due
// by the end of today (late ones too), and yesterday's new tickets. The
// scheduler runs it on weekday mornings; the worker sends the mails. It
// returns how many it queued.
func SendDigests(ctx context.Context) (int, error) {
	now := chrono.Now(ctx)
	today := chrono.StartOfDay(now)
	yesterday, err := OpenedOn(ctx, today.AddDate(0, 0, -1).Format("2006-01-02"))
	if err != nil {
		return 0, err
	}
	link, err := urls(ctx).Route("tickets.index")
	if err != nil {
		return 0, err
	}
	shop, _ := tenant.ShopID(ctx) // the agents of the context's shop (episode 69)
	agents, err := strata.Query[*models.User](ctx).Where(models.UserColRole, enums.RoleAgent).Where(models.UserColShopID, shop).OrderBy(models.UserColName).Get(ctx)
	if err != nil {
		return 0, err
	}
	for _, agent := range agents {
		tickets, err := strata.Query[*models.Ticket](ctx).
			Where(models.TicketColAgentID, agent.ID).
			Where(models.TicketColStatus, "<>", enums.StatusSolved).
			Where(models.TicketColDueAt, "<", today.AddDate(0, 0, 1)).
			OrderBy(models.TicketColDueAt).
			Get(ctx)
		if err != nil {
			return 0, err
		}
		digest := appmail.DailyDigest{Name: agent.Name, Day: now.Format("Monday 2 January"), Link: link,
			NewYesterday: yesterday.Total, UrgentYesterday: yesterday.Urgent}
		for _, t := range tickets {
			late := ""
			if t.DueAt.Before(now) {
				late = "yes"
				digest.Late++
			}
			if len(digest.Due) == appmail.DigestShows {
				digest.More++
				continue
			}
			digest.Due = append(digest.Due, map[string]string{
				"number": strconv.FormatInt(t.ID, 10), "subject": t.Subject, "time": t.DueAt.Format("15:04"), "late": late,
			})
		}
		if err := mail.To(agent).Queue(ctx, digest); err != nil {
			return 0, err
		}
	}
	return len(agents), nil
}
