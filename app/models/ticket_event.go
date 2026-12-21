package models

import (
	"github.com/samehelhawary/golara-framework/database/strata"
)

// TicketEvent is one line of a ticket's history: what changed, from what
// to what, and who did it. The TicketObserver writes them.
//
//golara:model
type TicketEvent struct {
	strata.IDModel
	TicketID int64   `db:"ticket_id"`
	UserID   *int64  `db:"user_id"`
	What     string  `db:"what"`
	From     *string `db:"from"`
	To       *string `db:"to"`

	User *User `rel:"belongsTo"`
}

// Line is the event as a sentence: "changed the status from New to Solved".
func (e *TicketEvent) Line() string {
	from, to := deref(e.From), deref(e.To)
	switch e.What {
	case "opened":
		return "opened the ticket"
	case "bin":
		return "moved the ticket to the bin"
	case "restored":
		return "took the ticket out of the bin"
	case "pdf":
		return "printed the ticket as a PDF"
	case "reminded": // to is the day it closes (episode 74)
		return "reminded the customer: without an answer, the ticket closes on " + to
	case "refund": // from is the amount, to what happened (episode 57)
		switch to {
		case "asked":
			return "asked to refund " + from
		case RefundPaid:
			return "paid the refund of " + from
		case "auto-approved":
			return "approved the refund of " + from + ": nobody decided in 3 days"
		case RefundExpired:
			return "let the refund of " + from + " expire: nobody decided in 3 days"
		case RefundWithdrawn:
			return "withdrew the refund of " + from
		default: // approved, declined
			return to + " the refund of " + from
		}
	case "agent":
		if to == "" {
			return "took " + from + " off the ticket"
		}
		if from == "" {
			return "gave the ticket to " + to
		}
		return "gave the ticket from " + from + " to " + to
	default:
		return "changed the " + e.What + " from " + from + " to " + to
	}
}

// Who is the name of the person, or "Porter" when nobody was signed in.
func (e *TicketEvent) Who() string {
	if e.User == nil {
		return "Porter"
	}
	return e.User.Name
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
