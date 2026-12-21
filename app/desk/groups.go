package desk

import (
	"time"

	"github.com/samehelhawary/golara-framework/support/collection"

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
	tomorrow := time.Now().Truncate(24*time.Hour).AddDate(0, 0, 1)
	parts := collection.GroupBy(collection.From(tickets), func(t *models.Ticket) string {
		switch {
		case t.Status == enums.StatusSolved:
			return "Solved"
		case t.Late():
			return "Late"
		case t.Left() < time.Hour:
			return "In the next hour"
		case t.DueAt.Before(tomorrow):
			return "Later today"
		}
		return "Tomorrow or later"
	})
	var groups []Group
	for _, name := range []string{"Late", "In the next hour", "Later today", "Tomorrow or later", "Solved"} {
		if part, ok := parts.Get(name); ok {
			groups = append(groups, Group{Name: name, Late: name == "Late", Tickets: part.ToSlice()})
		}
	}
	return groups
}
