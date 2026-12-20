package models

import (
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"

	"helpdesk/app/deadline"
	"helpdesk/app/enums"
)

// Ticket is a question of a customer, from new to solved.
//
//golara:model
type Ticket struct {
	strata.IDModel                // id (the ticket number), created_at, updated_at
	CustomerID     int64          `db:"customer_id"`
	AgentID        *int64         `db:"agent_id"` // nil: nobody has it yet
	Subject        string         `db:"subject" fillable:""`
	Priority       enums.Priority `db:"priority" fillable:""`
	Status         enums.Status   `db:"status"`
	DueAt          time.Time      `db:"due_at"`
	SolvedAt       *time.Time     `db:"solved_at"`

	Customer *Customer  `rel:"belongsTo"`
	Agent    *User      `rel:"belongsTo,foreignKey=agent_id"`
	Replies  []*Reply   `rel:"hasMany"`
	Tags     []*Tag     `rel:"belongsToMany"`
	Comments []*Comment `rel:"morphMany,name=commentable"`
}

// ScheduleFrom sets when the ticket is due: its priority's working hours,
// counted from the given time with the shop's opening hours (chapter 2).
func (t *Ticket) ScheduleFrom(from time.Time) error {
	d := deadline.Ticket{Subject: t.Subject, Priority: string(t.Priority), Created: from}
	if err := deadline.Default.SetDue(&d); err != nil {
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
// it has just arrived, 0 when it is late.
func (t *Ticket) Fuse() int {
	hours, err := t.Priority.Hours()
	if err != nil || hours == 0 || t.Late() {
		return 0
	}
	return min(100, int(100*t.Left().Hours()/float64(hours)))
}

// AgentName is the name of the agent, or "" when nobody has the ticket.
func (t *Ticket) AgentName() string {
	if t.Agent == nil {
		return ""
	}
	return t.Agent.Name
}
