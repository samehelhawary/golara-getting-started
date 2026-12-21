package controllers

import (
	"context"
	"errors"
	"math"
	"strconv"

	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	gerrors "github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/validation"
	"github.com/samehelhawary/golara-framework/workflow"

	"helpdesk/app/desk"
	"helpdesk/app/http/requests"
	"helpdesk/app/models"
	"helpdesk/app/workflows"
)

// RefundController: an agent asks for a refund on a ticket, a manager
// approves or declines it, and the Refund workflow does the rest.
type RefundController struct{}

// Store saves the request and starts its workflow: POST /tickets/1457/refunds.
func (RefundController) Store(c *http.Ctx) error {
	ticket, _ := routebind.Get[*models.Ticket](c, "ticket")
	me, _ := auth.UserAs[*models.User](c)
	req, err := validation.Validated[requests.StoreRefundRequest](c)
	if err != nil {
		return err
	}
	euros, _ := strconv.ParseFloat(req.Amount, 64) // the rules checked it
	refund := &models.Refund{TicketID: ticket.ID, AgentID: &me.ID, Amount: int(math.Round(euros * 100)), Reason: req.Reason, Status: models.RefundWaiting}

	conn, err := database.ManagerFrom(c).Connection()
	if err != nil {
		return err
	}
	// The refund and its run are saved together, or not at all. The run's
	// first step is queued when the transaction commits.
	err = conn.Transaction(c, func(ctx context.Context) error {
		if err := strata.Save(ctx, refund); err != nil {
			return err
		}
		run, err := workflow.Start(ctx, workflows.Refund{RefundID: refund.ID})
		if err != nil {
			return err
		}
		refund.RunID = &run
		if err := strata.Save(ctx, refund); err != nil {
			return err
		}
		return desk.RefundEvent(ctx, refund, &me.ID, "asked")
	})
	if err != nil {
		return err
	}
	return routing.Redirect(c).Route("tickets.show", ticket.ID).With("status", "Asked. A manager decides.").Send()
}

// Approve: POST /refunds/12/approve, for managers.
func (RefundController) Approve(c *http.Ctx) error { return decide(c, true) }

// Decline: POST /refunds/12/decline, for managers.
func (RefundController) Decline(c *http.Ctx) error { return decide(c, false) }

func decide(c *http.Ctx, approve bool) error {
	refund, _ := routebind.Get[*models.Refund](c, "refund")
	me, _ := auth.UserAs[*models.User](c)
	status := "Declined."
	if approve {
		status = "Approved. Porter pays it now."
	}
	err := desk.DecideRefund(c, refund, me, approve)
	if errors.Is(err, desk.ErrRefundDecided) {
		status, err = "Someone decided first.", nil
	}
	if err != nil {
		return err
	}
	return routing.Redirect(c).Route("tickets.show", refund.TicketID).With("status", status).Send()
}

// Withdraw: POST /refunds/12/withdraw, while no manager decided yet.
func (RefundController) Withdraw(c *http.Ctx) error {
	refund, _ := routebind.Get[*models.Refund](c, "refund")
	me, _ := auth.UserAs[*models.User](c)
	if refund.AgentID == nil || *refund.AgentID != me.ID {
		return gerrors.Abort(403) // only the agent who asked
	}
	status := "Withdrawn."
	err := desk.WithdrawRefund(c, refund, me)
	if errors.Is(err, desk.ErrRefundDecided) {
		status, err = "Too late: a manager decided already.", nil
	}
	if err != nil {
		return err
	}
	return routing.Redirect(c).Route("tickets.show", refund.TicketID).With("status", status).Send()
}
