package jobs

import (
	"context"

	"github.com/samehelhawary/golara-framework/queue"

	"helpdesk/app/desk"
)

func init() { queue.Register[RemindCustomer]("jobs.RemindCustomer") }

// RemindCustomer reminds one customer of a waiting ticket (episode 74).
// The job runs with the shop of the command that queued it.
type RemindCustomer struct {
	TicketID int64 `json:"ticket_id"`
}

// Handle sends the reminder; desk.Remind does nothing when the ticket is
// no longer waiting, or was reminded since.
func (j RemindCustomer) Handle(ctx context.Context) error { return desk.Remind(ctx, j.TicketID) }
