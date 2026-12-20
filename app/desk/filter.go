package desk

import (
	"strconv"
	"strings"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"

	"helpdesk/app/enums"
	"helpdesk/app/models"
)

// PerPage is how many tickets one page of the desk shows.
const PerPage = 20

// Filter is what the desk is filtered by. Every field comes from the
// address, so a filtered page can be shared as a link.
type Filter struct {
	Search string // ?q=: words in the subject, the customer's name or email, or a ticket number
	Status string // ?status=: "" for the open tickets, one status, or "all"
	Late   bool   // ?late=1: only the open tickets past their deadline
}

// Filtered reports whether the desk shows less than all open tickets.
func (f Filter) Filtered() bool { return f.Search != "" || f.Status != "" || f.Late }

// Scope returns the conditions of the filter, at the time now.
func (f Filter) Scope(now time.Time) func(*strata.Q[*models.Ticket]) {
	return func(q *strata.Q[*models.Ticket]) {
		switch status := enums.Status(f.Status); {
		case f.Late:
			q.Scope(models.LateAt(now))
		case f.Status == "all":
		case status.Valid():
			q.Where(models.TicketColStatus, status)
		default:
			q.Scope(models.Open)
		}
		if f.Search == "" {
			return
		}
		// One group in brackets, so "or" doesn't escape the status above.
		q.Where(func(q *strata.Q[*models.Ticket]) {
			q.WhereLike(models.TicketColSubject, "%"+f.Search+"%").
				OrWhereHas(models.TicketRel.Customer, func(c *strata.Q[*models.Customer]) {
					c.WhereLike(models.CustomerColName, "%"+f.Search+"%").
						OrWhere(func(c *strata.Q[*models.Customer]) {
							c.WhereLike(models.CustomerColEmail, "%"+f.Search+"%")
						})
				})
			if id, err := strconv.Atoi(strings.TrimPrefix(f.Search, "#")); err == nil {
				q.OrWhere(models.TicketColID, id)
			}
		})
	}
}
