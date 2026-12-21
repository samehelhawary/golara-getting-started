package commands

import (
	"context"
	"strconv"
	"time"

	"github.com/samehelhawary/golara-framework/console"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/enums"
	"helpdesk/app/models"
	"helpdesk/app/tenant"
)

// CloseStaleTickets solves the tickets that have waited too long for their
// customer: waiting, and no message for days. It asks before it closes
// anything, unless --force says yes (the scheduler runs it with --force).
type CloseStaleTickets struct{}

// Signature is the name, the arguments and the options of the command.
func (CloseStaleTickets) Signature() string {
	return "tickets:close-stale" +
		" {days=14 : Close tickets with no message for this many days}" +
		" {--force : Close them without asking}"
}

// Description is what the command does, in the list of commands.
func (CloseStaleTickets) Description() string {
	return "Close the tickets that have waited too long for their customer"
}

// Handle closes the stale tickets, with a progress bar.
func (CloseStaleTickets) Handle(ctx context.Context, io *console.IO) error {
	days, err := strconv.Atoi(io.Argument("days"))
	if err != nil || days < 1 {
		return console.Fail("days must be a positive number, got %q", io.Argument("days"))
	}
	// Each shop in turn (episode 69): a command has no shop of its own.
	return tenant.Each(ctx, func(ctx context.Context, shop string) error {
		io.Line(shop + ":")
		return closeStale(ctx, io, days)
	})
}

// closeStale closes the stale tickets of the context's shop.
func closeStale(ctx context.Context, io *console.IO, days int) error {
	cutoff := chrono.Now(ctx).AddDate(0, 0, -days)
	stale := func() *strata.Q[*models.Ticket] {
		return strata.Query[*models.Ticket](ctx).
			Where(models.TicketColStatus, enums.StatusWaiting).
			Where(models.TicketColCreatedAt, "<", cutoff).
			WhereDoesntHave(models.TicketRel.Replies, func(q *strata.Q[*models.Reply]) {
				q.Where(models.ReplyColCreatedAt, ">=", cutoff)
			})
	}
	total, err := stale().Count(ctx)
	if err != nil {
		return err
	}
	if total == 0 {
		io.Info("No ticket has waited more than " + strconv.Itoa(days) + " days.")
		return nil
	}
	if !io.OptionBool("force") {
		ok, err := io.Confirm("Close "+strconv.FormatInt(total, 10)+" tickets that have waited more than "+strconv.Itoa(days)+" days?", false)
		if err != nil {
			return err
		}
		if !ok {
			io.Warn("Nothing was closed.")
			return console.Exit(2)
		}
	}
	started, closed := time.Now(), 0
	bar := io.Progress(int(total))
	// ChunkByID: a closed ticket leaves the query, and the next chunk
	// still starts after the last id.
	_, err = stale().ChunkByID(ctx, 20, func(tickets []*models.Ticket, _ int) error {
		for _, t := range tickets {
			t.Status = enums.StatusSolved
			if err := strata.Save(ctx, t); err != nil {
				return err
			}
			closed++
		}
		bar.Advance(len(tickets))
		return nil
	})
	if err != nil {
		return err
	}
	bar.Finish()
	io.Components().Info("Closed " + strconv.Itoa(closed) + " tickets in " + time.Since(started).Round(time.Millisecond).String() + ".")
	return nil
}
