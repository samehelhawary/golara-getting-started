// Package deadline works out when a ticket must have its first answer.
package deadline

import "time"

// Policy holds the rules of one shop: the hours allowed for each priority.
type Policy struct {
	Urgent int
	High   int
	Normal int
	Low    int
}

// Default is the policy of Northlight Bikes.
var Default = Policy{Urgent: 2, High: 8, Normal: 10, Low: 30}

// Ticket is what the rules need to know about a ticket.
type Ticket struct {
	Subject  string
	Priority string
	Created  time.Time
	Due      time.Time
}

// Hours returns how many hours we have to answer a ticket.
func (p Policy) Hours(priority string) int {
	switch priority {
	case "urgent":
		return p.Urgent
	case "high":
		return p.High
	case "low":
		return p.Low
	default:
		return p.Normal
	}
}

// SetDue works out when the ticket is due, and writes it on the ticket.
func (p Policy) SetDue(t *Ticket) {
	hours := time.Duration(p.Hours(t.Priority)) * time.Hour
	t.Due = t.Created.Add(hours)
}
