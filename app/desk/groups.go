package desk

import (
	"time"

	"helpdesk/app/enums"
	"helpdesk/app/models"
)

// Group is a part of the ticket list, such as "Late".
type Group struct {
	Name    string
	Late    bool
	Tickets []*models.Ticket
}

// Groups puts the tickets in the parts of the list: late, in the next
// hour, later today, and tomorrow or later. Empty parts are left out.
func Groups(tickets []*models.Ticket) []Group {
	groups := []Group{{Name: "Late", Late: true}, {Name: "In the next hour"}, {Name: "Later today"}, {Name: "Tomorrow or later"}, {Name: "Solved"}}
	tomorrow := time.Now().Truncate(24*time.Hour).AddDate(0, 0, 1)
	for _, t := range tickets {
		switch {
		case t.Status == enums.StatusSolved:
			groups[4].Tickets = append(groups[4].Tickets, t)
		case t.Late():
			groups[0].Tickets = append(groups[0].Tickets, t)
		case t.Left() < time.Hour:
			groups[1].Tickets = append(groups[1].Tickets, t)
		case t.DueAt.Before(tomorrow):
			groups[2].Tickets = append(groups[2].Tickets, t)
		default:
			groups[3].Tickets = append(groups[3].Tickets, t)
		}
	}
	var full []Group
	for _, g := range groups {
		if len(g.Tickets) > 0 {
			full = append(full, g)
		}
	}
	return full
}
