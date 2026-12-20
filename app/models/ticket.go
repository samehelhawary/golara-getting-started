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
}
