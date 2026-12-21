package desk

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/mail"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/enums"
	appmail "helpdesk/app/mail"
	"helpdesk/app/models"
)

// A ticket that waits for its customer gets a reminder after RemindAfter
// without a message, and tickets:close-stale closes it after CloseAfter
// (episode 74).
const (
	RemindAfter = 7 * 24 * time.Hour
	CloseAfter  = 14 * 24 * time.Hour
)

// waitingSince are the waiting tickets of the context's shop with no
// message since cutoff.
func waitingSince(ctx context.Context, cutoff time.Time) *strata.Q[*models.Ticket] {
	return strata.Query[*models.Ticket](ctx).
		Where(models.TicketColStatus, enums.StatusWaiting).
		Where(models.TicketColCreatedAt, "<", cutoff).
		WhereDoesntHave(models.TicketRel.Replies, func(q *strata.Q[*models.Reply]) {
			q.Where(models.ReplyColCreatedAt, ">=", cutoff)
		})
}

// DueForReminder are the tickets whose customer should get a reminder now:
// waiting a week without a message, and not reminded in that week.
func DueForReminder(ctx context.Context, now time.Time) ([]*models.Ticket, error) {
	cutoff := now.Add(-RemindAfter)
	return waitingSince(ctx, cutoff).
		Where(func(q *strata.Q[*models.Ticket]) {
			q.WhereNull(models.TicketColRemindedAt).OrWhere(models.TicketColRemindedAt, "<", cutoff)
		}).
		OrderBy(models.TicketColID).Get(ctx)
}

// Remind mails the customer that the ticket waits for them, and when it
// closes, and writes it in the ticket's history. A ticket that is no
// longer waiting, or was reminded since, gets nothing.
func Remind(ctx context.Context, ticketID int64) error {
	now := chrono.Now(ctx)
	ticket, found, err := strata.Query[*models.Ticket](ctx).With(models.TicketRel.Customer).Find(ctx, ticketID)
	if err != nil || !found || ticket.Status != enums.StatusWaiting {
		return err
	}
	if ticket.RemindedAt != nil && ticket.RemindedAt.After(now.Add(-RemindAfter)) {
		return nil
	}
	last, err := lastMessageAt(ctx, ticket)
	if err != nil {
		return err
	}
	closes := last.Add(CloseAfter).Format("Monday 2 January")
	link, err := FollowLink(ctx, ticket.ID)
	if err != nil {
		return err
	}
	if _, err := mail.To(ticket.Customer).Send(ctx, appmail.WaitingReminder{
		Number: ticket.ID, Subject: ticket.Subject, Name: ticket.Customer.Name, Closes: closes, Link: link,
	}); err != nil {
		return err
	}
	ticket.RemindedAt = &now
	if err := strata.Save(ctx, ticket); err != nil {
		return err
	}
	return strata.Save(ctx, &models.TicketEvent{TicketID: ticket.ID, What: "reminded", To: &closes})
}

// lastMessageAt is when the last message on the ticket was written, or
// when the ticket was opened.
func lastMessageAt(ctx context.Context, ticket *models.Ticket) (time.Time, error) {
	last, found, err := strata.Query[*models.Reply](ctx).Where(models.ReplyColTicketID, ticket.ID).
		OrderByDesc(models.ReplyColCreatedAt).First(ctx)
	if err != nil || !found {
		return ticket.CreatedAt, err
	}
	return last.CreatedAt, nil
}
