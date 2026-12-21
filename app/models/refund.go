package models

import (
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/support/number"
)

// The steps of a refund (episode 57).
const (
	RefundWaiting   = "waiting"   // for a manager
	RefundApproved  = "approved"  // and on its way to the bank
	RefundPaid      = "paid"      // the bank took it
	RefundDeclined  = "declined"  // by a manager
	RefundWithdrawn = "withdrawn" // by the agent, before a manager decided
	RefundExpired   = "expired"   // nobody decided in time, and it was too big to approve by rule (episode 58)
)

// Refund is money back for a customer: an agent asks, a manager decides,
// and the Refund workflow (app/workflows) does the rest.
//
//golara:model
type Refund struct {
	strata.IDModel
	TicketID  int64      `db:"ticket_id"`
	AgentID   *int64     `db:"agent_id"`
	Amount    int        `db:"amount"` // cents
	Reason    string     `db:"reason"`
	Status    string     `db:"status"`
	RunID     *string    `db:"run_id"`
	DecidedBy *int64     `db:"decided_by"`
	DecidedAt *time.Time `db:"decided_at"`
	Payment   *string    `db:"payment"`
	PaidAt    *time.Time `db:"paid_at"`

	Ticket  *Ticket `rel:"belongsTo"`
	Agent   *User   `rel:"belongsTo"`
	Decider *User   `rel:"belongsTo,foreignKey=decided_by"`
}

// Euros is the amount as people read it: "€45.00".
func (r *Refund) Euros() string {
	return number.Currency(float64(r.Amount)/100, number.In("EUR")) // "€12.50" (episode 71)
}

// Open says the refund isn't finished: still waiting, or approved and not
// paid yet.
func (r *Refund) Open() bool { return r.Status == RefundWaiting || r.Status == RefundApproved }
