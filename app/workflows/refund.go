package workflows

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/samehelhawary/golara-framework/workflow"

	"helpdesk/app/desk"
)

func init() { workflow.Register[Refund]("refund") }

// Refund takes a refund from the agent's request to the bank: it asks the
// managers, waits for one of them to decide, and pays. It may wait for
// days, and the worker may restart in between: every step's result is
// saved, so a step that ran never runs again.
//
// Its only input is the refund's ID, stored with the run as JSON. The
// refund itself is read in the steps, never here: Handle is replayed from
// the top on every advance, and must make the same calls each time.
type Refund struct {
	RefundID int64 `json:"refund_id"`
}

// Handle is the refund's whole life, as one function.
func (w Refund) Handle(run *workflow.Run) error {
	if err := run.Do("ask the managers", func(ctx context.Context) error {
		return desk.AskManagers(ctx, w.RefundID)
	}); err != nil {
		return err
	}

	// A second workflow reminds the managers each day (episode 58).
	// Runs that were already waiting when this step came have the wait
	// here in their history: for them, Changed is false, and they go on
	// as before, without reminders.
	if run.Changed("reminders") {
		if err := run.Do("start the reminders", func(ctx context.Context) error {
			_, err := workflow.StartOnce(ctx, fmt.Sprint("refund-reminders:", w.RefundID), RefundReminders{RefundID: w.RefundID})
			return err
		}); err != nil {
			return err
		}
	}

	// The run sleeps here, holding no worker, until a manager decides
	// (desk.DecideRefund resumes it), for three days at most. Then the
	// rule decides.
	decision, err := workflow.WaitFor[desk.Decision](run, "manager", workflow.Within(desk.DecideWithin))
	if errors.Is(err, workflow.ErrTimedOut) {
		decision, err = workflow.Step(run, "nobody decided", func(ctx context.Context) (desk.Decision, error) {
			return desk.DecideByRule(ctx, w.RefundID)
		})
	}
	if err != nil {
		return err
	}
	if !decision.Approved {
		return nil // declined, or expired: the refund says so already
	}

	// The bank may be down: try 5 times, a minute apart, then ten.
	payment, err := workflow.Step(run, "pay", func(ctx context.Context) (string, error) {
		step, _ := workflow.CurrentStep(ctx)
		return desk.PayRefund(ctx, w.RefundID, step.Key)
	}, workflow.Tries(5), workflow.Backoff(time.Minute, 10*time.Minute))
	if err != nil {
		return err
	}
	if err := run.Do("paid", func(ctx context.Context) error {
		return desk.RefundPaid(ctx, w.RefundID, payment)
	}); err != nil {
		return err
	}
	return run.SetOutput(payment)
}
