package commands

import (
	"context"
	"fmt"

	"github.com/samehelhawary/golara-framework/bus"
	"github.com/samehelhawary/golara-framework/console"
	"github.com/samehelhawary/golara-framework/support/chrono"
	"github.com/samehelhawary/golara-framework/support/str"

	"helpdesk/app/desk"
	"helpdesk/app/jobs"
	"helpdesk/app/tenant"
)

// RemindWaiting queues a reminder for every ticket that has waited a week
// for its customer (episode 74). The scheduler runs it every morning.
type RemindWaiting struct{}

// Signature is the name of the command.
func (RemindWaiting) Signature() string { return "tickets:remind" }

// Description is what the command does, in the list of commands.
func (RemindWaiting) Description() string {
	return "Remind the customers of the tickets that have waited a week for them"
}

// Handle queues the reminders, shop by shop.
func (RemindWaiting) Handle(ctx context.Context, io *console.IO) error {
	return tenant.Each(ctx, func(ctx context.Context, shop string) error {
		tickets, err := desk.DueForReminder(ctx, chrono.Now(ctx))
		if err != nil {
			return err
		}
		for _, t := range tickets {
			if err := bus.Dispatch(ctx, jobs.RemindCustomer{TicketID: t.ID}); err != nil {
				return err
			}
		}
		io.Components().TwoColumnDetail(shop, fmt.Sprintf("%d %s", len(tickets), str.Plural("reminder", len(tickets))))
		return nil
	})
}
