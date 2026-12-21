package models

import (
	"github.com/samehelhawary/golara-framework/database/strata"
)

// Reply is one message on a ticket: from the customer, or from an agent.
//
//golara:model
type Reply struct {
	strata.IDModel
	TicketID int64  `db:"ticket_id"`
	UserID   *int64 `db:"user_id"` // the agent who wrote it; nil for the customer
	Body     string `db:"body" fillable:""`

	Ticket      *Ticket       `rel:"belongsTo"`
	User        *User         `rel:"belongsTo"`
	Attachments []*Attachment `rel:"hasMany"`
}

// ByTeam reports whether an agent wrote the reply.
func (r *Reply) ByTeam() bool { return r.UserID != nil }
