package enums

import "slices"

// Status is where a ticket is on its way from new to solved.
type Status string

const (
	StatusNew     Status = "new"     // nobody has answered yet
	StatusOpen    Status = "open"    // the team is on it
	StatusWaiting Status = "waiting" // waiting for the customer
	StatusSolved  Status = "solved"
)

// Statuses are all cases, in order.
var Statuses = []Status{StatusNew, StatusOpen, StatusWaiting, StatusSolved}

// Valid reports whether s is one of the statuses.
func (s Status) Valid() bool { return slices.Contains(Statuses, s) }

// Label is what people read.
func (s Status) Label() string {
	switch s {
	case StatusNew:
		return "New"
	case StatusWaiting:
		return "Waiting for customer"
	case StatusSolved:
		return "Solved"
	default:
		return "Waiting for us"
	}
}

// Badge is the look of the status: "ok" for new tickets, plain otherwise.
func (s Status) Badge() string {
	if s == StatusNew {
		return "ok"
	}
	return ""
}
