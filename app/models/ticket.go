package models

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	gevents "github.com/samehelhawary/golara-framework/events"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/deadline"
	"helpdesk/app/enums"
	"helpdesk/app/events"
	"helpdesk/app/tenant"
)

// Ticket is a question of a customer, from new to solved.
//
//golara:model
type Ticket struct {
	strata.IDModel                    // id (the ticket number), created_at, updated_at
	strata.SoftDeletes                // deleted_at: a deleted ticket goes to the bin
	ShopID             int64          `db:"shop_id"` // the shop it was sent to (episode 69)
	CustomerID         int64          `db:"customer_id"`
	AgentID            *int64         `db:"agent_id"` // nil: nobody has it yet
	Subject            string         `db:"subject" fillable:""`
	Priority           enums.Priority `db:"priority" fillable:""`
	Status             enums.Status   `db:"status"`
	DueAt              time.Time      `db:"due_at"`
	SolvedAt           *time.Time     `db:"solved_at"`
	RemindedAt         *time.Time     `db:"reminded_at"` // the customer's last reminder of a waiting ticket (episode 74)
	// DeadlineNotice is the last deadline warning the agent got:
	// DeadlineSoon or DeadlineLate; nil: none yet (desk.WarnDeadlines).
	DeadlineNotice *string `db:"deadline_notice"`

	Customer    *Customer      `rel:"belongsTo"`
	Agent       *User          `rel:"belongsTo,foreignKey=agent_id"`
	Replies     []*Reply       `rel:"hasMany"`
	Refunds     []*Refund      `rel:"hasMany"`
	Attachments []*Attachment  `rel:"hasMany"`
	Tags        []*Tag         `rel:"belongsToMany"`
	Comments    []*Comment     `rel:"morphMany,name=commentable"`
	History     []*TicketEvent `rel:"hasMany"`
}

// Creating is a hook: a new ticket belongs to the shop of the context
// (episode 69), and there is no ticket without a shop.
func (t *Ticket) Creating(ctx context.Context) error {
	if t.ShopID != 0 {
		return nil
	}
	id, ok := tenant.ShopID(ctx)
	if !ok {
		return tenant.ErrNoShop
	}
	t.ShopID = id
	return nil
}

// The deadline warnings an agent gets about a ticket.
const (
	DeadlineSoon = "soon" // due within half an hour
	DeadlineLate = "late" // past its deadline
)

// Saving is a hook: Strata runs it before every insert and update. A solved
// ticket gets its solved time, and a ticket opened again loses it. A new
// deadline (another priority) earns new warnings.
func (t *Ticket) Saving(ctx context.Context) error {
	switch {
	case t.Status == enums.StatusSolved && t.SolvedAt == nil:
		now := chrono.Now(ctx)
		t.SolvedAt = &now
	case t.Status != enums.StatusSolved:
		t.SolvedAt = nil
	}
	if t.ID != 0 && strata.IsDirty(t, TicketColDueAt) {
		t.DeadlineNotice = nil
	}
	return nil
}

// Saved is a hook too, after every insert and update: a ticket whose
// status just became solved tells the app (episode 62). In Saved the
// model still reports what changed.
func (t *Ticket) Saved(ctx context.Context) error {
	if t.Status == enums.StatusSolved && strata.IsDirty(t, TicketColStatus) {
		return gevents.Dispatch(ctx, events.TicketSolved{TicketID: t.ID})
	}
	return nil
}

// ScheduleFrom sets when the ticket is due: its priority's working hours,
// counted from the given time with the shop's opening hours (chapter 2),
// by the rules the managers set (desk.Policy, episode 64).
func (t *Ticket) ScheduleFrom(rules deadline.Policy, from time.Time) error {
	d := deadline.Ticket{Subject: t.Subject, Priority: string(t.Priority), Created: from}
	if err := rules.SetDue(&d); err != nil {
		return err
	}
	t.DueAt = d.Due
	return nil
}

// Late reports whether the ticket is past its deadline and not solved.
func (t *Ticket) Late() bool { return t.SolvedAt == nil && time.Now().After(t.DueAt) }

// Left is the time until the deadline; below zero when late.
func (t *Ticket) Left() time.Duration { return time.Until(t.DueAt) }

// Fuse is how much of its time the ticket has left, in percent: 100 when
// it has just arrived, 0 when it is late. Its time runs from when it came
// in to its deadline, whatever the rules were then (episode 64).
func (t *Ticket) Fuse() int {
	total := t.DueAt.Sub(t.CreatedAt)
	if total <= 0 || t.Late() {
		return 0
	}
	return max(0, min(100, int(100*t.Left()/total)))
}

// AgentName is the name of the agent, or "" when nobody has the ticket.
func (t *Ticket) AgentName() string {
	if t.Agent == nil {
		return ""
	}
	return t.Agent.Name
}

// Open is a scope: the tickets that are not solved yet.
func Open(q *strata.Q[*Ticket]) {
	q.Where(TicketColStatus, "<>", enums.StatusSolved)
}

// LateAt is a scope: the open tickets past their deadline at the given time.
func LateAt(now time.Time) func(*strata.Q[*Ticket]) {
	return func(q *strata.Q[*Ticket]) {
		q.Scope(Open).Where(TicketColDueAt, "<", now)
	}
}

// BinDays is how long a deleted ticket stays in the bin.
const BinDays = 30

// Prunable selects the tickets that have been in the bin for longer than
// BinDays: "golara dock app model:prune" deletes them for good.
func (*Ticket) Prunable(q *strata.Q[*Ticket]) *strata.Q[*Ticket] {
	return q.OnlyTrashed().Where(TicketColDeletedAt, "<", time.Now().AddDate(0, 0, -BinDays))
}
