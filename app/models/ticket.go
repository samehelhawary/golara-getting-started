package models

import (
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
)

// Ticket is a question of a customer, from new to solved.
//
//golara:model
type Ticket struct {
	strata.IDModel            // id (the ticket number), created_at, updated_at
	CustomerID     int64      `db:"customer_id"`
	AgentID        *int64     `db:"agent_id"` // nil: nobody has it yet
	Subject        string     `db:"subject" fillable:""`
	Priority       string     `db:"priority" fillable:""`
	Status         string     `db:"status"`
	DueAt          time.Time  `db:"due_at"`
	SolvedAt       *time.Time `db:"solved_at"`

	Customer *Customer  `rel:"belongsTo"`
	Agent    *User      `rel:"belongsTo,foreignKey=agent_id"`
	Replies  []*Reply   `rel:"hasMany"`
	Tags     []*Tag     `rel:"belongsToMany"`
	Comments []*Comment `rel:"morphMany,name=commentable"`
}

// Late reports whether the ticket is past its deadline and not solved.
func (t *Ticket) Late() bool { return t.SolvedAt == nil && time.Now().After(t.DueAt) }

// Left is the time until the deadline; below zero when late.
func (t *Ticket) Left() time.Duration { return time.Until(t.DueAt) }

// AgentName is the name of the agent, or "" when nobody has the ticket.
func (t *Ticket) AgentName() string {
	if t.Agent == nil {
		return ""
	}
	return t.Agent.Name
}
