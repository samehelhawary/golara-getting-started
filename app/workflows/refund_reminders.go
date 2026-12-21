package workflows

import (
	"context"
	"fmt"
	"time"

	"github.com/samehelhawary/golara-framework/workflow"

	"helpdesk/app/desk"
)

func init() { workflow.Register[RefundReminders]("refund-reminders") }

// RefundReminders asks the managers again, a day and two days after the
// agent asked, while nobody has decided. On the third day the Refund
// workflow's rule decides. Each sleep holds no worker.
type RefundReminders struct {
	RefundID int64 `json:"refund_id"`
}

// Handle sleeps a day, reminds, and once more.
func (w RefundReminders) Handle(run *workflow.Run) error {
	for day := 1; day <= 2; day++ {
		if err := run.Sleep(24 * time.Hour); err != nil {
			return err
		}
		// Each step needs its own name: "remind, day 1", "remind, day 2".
		waiting, err := workflow.Step(run, fmt.Sprintf("remind, day %d", day), func(ctx context.Context) (bool, error) {
			return desk.RemindManagers(ctx, w.RefundID)
		})
		if err != nil || !waiting {
			return err // decided, withdrawn, or an error
		}
	}
	return nil
}
