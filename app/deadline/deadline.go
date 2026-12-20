// Package deadline works out when a ticket must have its first answer.
package deadline

import (
	"slices"
	"time"
)

// Policy holds the rules of one shop: the working hours allowed for each
// priority, and when the shop is open.
type Policy struct {
	Urgent int
	High   int
	Normal int
	Low    int

	Opens    int
	Closes   int
	Weekend  []time.Weekday
	Holidays map[string]string // the date, such as "2026-12-25", and its name
}

// Default is the policy of Northlight Bikes.
var Default = Policy{
	Urgent: 2, High: 8, Normal: 10, Low: 30,
	Opens: 8, Closes: 18,
	Weekend: []time.Weekday{time.Saturday, time.Sunday},
	Holidays: map[string]string{
		"2026-12-25": "Christmas Day",
		"2027-01-01": "New Year's Day",
	},
}

// Ticket is what the rules need to know about a ticket.
type Ticket struct {
	Subject  string
	Priority string
	Created  time.Time
	Due      time.Time
}

// Hours returns how many working hours we have to answer a ticket.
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
	left := time.Duration(p.Hours(t.Priority)) * time.Hour
	now := t.Created
	for {
		opens, closes := p.at(now, p.Opens), p.at(now, p.Closes)
		if now.Before(opens) {
			now = opens
		}
		if p.Open(now) && now.Before(closes) {
			today := closes.Sub(now)
			if left <= today {
				t.Due = now.Add(left)
				return
			}
			left -= today
		}
		now = p.at(now.AddDate(0, 0, 1), p.Opens)
	}
}

// Open tells whether the shop works on this day.
func (p Policy) Open(day time.Time) bool {
	if slices.Contains(p.Weekend, day.Weekday()) {
		return false
	}
	_, holiday := p.Holidays[day.Format(time.DateOnly)]
	return !holiday
}

// at returns the given hour on the same day.
func (p Policy) at(day time.Time, hour int) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), hour, 0, 0, 0, day.Location())
}

// SortByDue puts the ticket that is due first at the top.
func SortByDue(tickets []Ticket) {
	slices.SortFunc(tickets, func(a, b Ticket) int {
		return a.Due.Compare(b.Due)
	})
}
