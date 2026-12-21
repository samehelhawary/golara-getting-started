package desk

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/log"
	"github.com/samehelhawary/golara-framework/notify"
	"github.com/samehelhawary/golara-framework/support/chrono"
	"github.com/samehelhawary/golara-framework/workflow"

	"helpdesk/app/enums"
	"helpdesk/app/models"
	"helpdesk/app/notifications"
)

// ErrRefundDecided is a decision or a withdrawal that comes too late:
// someone else already decided, or the agent withdrew it.
var ErrRefundDecided = errors.New("this refund was already decided")

// AskManagers tells every admin that a refund waits for them: in the bell,
// and by mail. It is the workflow's first step.
func AskManagers(ctx context.Context, refundID int64) error {
	refund, err := findRefund(ctx, refundID, models.RefundRel.Ticket, models.RefundRel.Agent)
	if err != nil {
		return err
	}
	managers, err := strata.Query[*models.User](ctx).Where(models.UserColRole, enums.RoleAdmin).Get(ctx)
	if err != nil {
		return err
	}
	link, err := urls(ctx).Route("tickets.show", refund.TicketID)
	if err != nil {
		return err
	}
	asked := notifications.RefundAsked{
		Ticket: refund.TicketID, Subject: refund.Ticket.Subject, Agent: refund.Agent.Name,
		Amount: refund.Euros(), Reason: refund.Reason, Link: link,
	}
	for _, m := range managers {
		if err := notify.Send(ctx, m, asked); err != nil {
			return err
		}
	}
	return nil
}

// DecideRefund records a manager's decision and hands it to the waiting
// workflow run. Only the first decision counts: a second click, or a
// second manager, gets ErrRefundDecided.
func DecideRefund(ctx context.Context, refund *models.Refund, manager *models.User, approve bool) error {
	status := models.RefundDeclined
	if approve {
		status = models.RefundApproved
	}
	now := chrono.Now(ctx)
	// "Where status is waiting" makes the check and the change one step in
	// the database: two managers can't both win.
	n, err := strata.Query[*models.Refund](ctx).
		Where(models.RefundColID, refund.ID).Where(models.RefundColStatus, models.RefundWaiting).
		Update(ctx, map[string]any{models.RefundColStatus: status, models.RefundColDecidedBy: manager.ID, models.RefundColDecidedAt: now})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrRefundDecided
	}
	refund.Status, refund.DecidedBy, refund.DecidedAt = status, &manager.ID, &now
	if err := RefundEvent(ctx, refund, &manager.ID, status); err != nil {
		return err
	}
	return workflow.Resume(ctx, *refund.RunID, "manager", Decision{Approved: approve, By: manager.ID})
}

// Decision is what the waiting run receives from the manager.
type Decision struct {
	Approved bool  `json:"approved"`
	By       int64 `json:"by"`
}

// WithdrawRefund is the agent changing their mind before a manager
// decided: the run is cancelled.
func WithdrawRefund(ctx context.Context, refund *models.Refund, agent *models.User) error {
	n, err := strata.Query[*models.Refund](ctx).
		Where(models.RefundColID, refund.ID).Where(models.RefundColStatus, models.RefundWaiting).
		Update(ctx, map[string]any{models.RefundColStatus: models.RefundWithdrawn})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrRefundDecided
	}
	refund.Status = models.RefundWithdrawn
	if err := RefundEvent(ctx, refund, &agent.ID, models.RefundWithdrawn); err != nil {
		return err
	}
	return workflow.Cancel(ctx, *refund.RunID)
}

// BankTakes is how long the bank takes to answer. Tests make it 0.
var BankTakes = 3 * time.Second

// PayRefund sends the money back to the customer and returns the bank's
// reference. The bank arrives in episode 61; until then this stands in
// for it, slowly. The key is the same for every try of the step, so the
// bank pays a retried refund only once.
func PayRefund(ctx context.Context, refundID int64, key string) (string, error) {
	log.Info(ctx, "refund: asking the bank", "refund", refundID)
	select {
	case <-time.After(BankTakes):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	sum := sha256.Sum256([]byte(key))
	return "PAY-" + hex.EncodeToString(sum[:4]), nil
}

// RefundPaid records the bank's reference: the refund is done.
func RefundPaid(ctx context.Context, refundID int64, payment string) error {
	refund, err := findRefund(ctx, refundID)
	if err != nil {
		return err
	}
	now := chrono.Now(ctx)
	refund.Status, refund.Payment, refund.PaidAt = models.RefundPaid, &payment, &now
	if err := strata.Save(ctx, refund); err != nil {
		return err
	}
	return RefundEvent(ctx, refund, nil, models.RefundPaid) // nobody: Porter did it
}

func findRefund(ctx context.Context, id int64, with ...any) (*models.Refund, error) {
	refund, found, err := strata.Query[*models.Refund](ctx).With(with...).Where(models.RefundColID, id).First(ctx)
	if err == nil && !found {
		err = errors.New("refund not found")
	}
	return refund, err
}

// RefundEvent writes the line in the ticket's history: "asked to refund
// 45.00 €".
func RefundEvent(ctx context.Context, refund *models.Refund, by *int64, what string) error {
	amount := refund.Euros()
	return strata.Save(ctx, &models.TicketEvent{TicketID: refund.TicketID, UserID: by, What: "refund", From: &amount, To: &what})
}
