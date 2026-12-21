package desk

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/notify"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/enums"
	"helpdesk/app/models"
	"helpdesk/app/notifications"
)

// WarnBefore is how long before its deadline an agent hears about a
// ticket.
const WarnBefore = 30 * time.Minute

// WarnDeadlines tells agents about their open tickets that are due within
// WarnBefore, and again when they turn late: each warning once. The
// scheduler runs it every minute. It returns how many warnings went out.
func WarnDeadlines(ctx context.Context) (int, error) {
	now := chrono.Now(ctx)
	tickets, err := strata.Query[*models.Ticket](ctx).
		With(models.TicketRel.Agent).
		WhereNotNull(models.TicketColAgentID).
		Where(models.TicketColStatus, "<>", enums.StatusSolved).
		Where(models.TicketColDueAt, "<=", now.Add(WarnBefore)).
		Where(func(q *strata.Q[*models.Ticket]) {
			q.WhereNull(models.TicketColDeadlineNotice).OrWhere(models.TicketColDeadlineNotice, models.DeadlineSoon)
		}).
		OrderBy(models.TicketColDueAt).
		Get(ctx)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, t := range tickets {
		late := !t.DueAt.After(now)
		notice := models.DeadlineSoon
		if late {
			notice = models.DeadlineLate
		}
		if t.DeadlineNotice != nil && *t.DeadlineNotice == notice {
			continue // warned already; it isn't late yet
		}
		t.DeadlineNotice = &notice
		if err := strata.Save(ctx, t); err != nil {
			return sent, err
		}
		link, err := urls(ctx).Route("tickets.show", t.ID)
		if err != nil {
			return sent, err
		}
		err = notify.Send(ctx, t.Agent, notifications.DeadlineWarning{
			Ticket: t.ID, Subject: t.Subject, Due: t.DueAt.Format("15:04"), Late: late, Link: link,
		})
		if err != nil {
			return sent, err
		}
		sent++
	}
	return sent, nil
}
