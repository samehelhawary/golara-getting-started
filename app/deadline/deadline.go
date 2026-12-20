// Package deadline works out when a ticket must have its first answer.
package deadline

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// ErrUnknownPriority means that a ticket has a priority we don't have.
var ErrUnknownPriority = errors.New("unknown priority")

// ErrNeverOpen means that a policy has no working day in a whole year.
var ErrNeverOpen = errors.New("the shop is never open")

// Clock tells the time. A test can use one that stands still.
type Clock interface {
	Now() time.Time
}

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
func (p Policy) Hours(priority string) (int, error) {
	switch priority {
	case "urgent":
		return p.Urgent, nil
	case "high":
		return p.High, nil
	case "low":
		return p.Low, nil
	case "normal":
		return p.Normal, nil
	default:
		return 0, fmt.Errorf("%w %q: use low, normal, high or urgent", ErrUnknownPriority, priority)
	}
}

// SetDue works out when the ticket is due, and writes it on the ticket.
func (p Policy) SetDue(t *Ticket) error {
	hours, err := p.Hours(t.Priority)
	if err != nil {
		return fmt.Errorf("ticket %q: %w", t.Subject, err)
	}

	left := time.Duration(hours) * time.Hour
	now := t.Created
	for range 366 {
		opens, closes := p.at(now, p.Opens), p.at(now, p.Closes)
		if now.Before(opens) {
			now = opens
		}
		if p.Open(now) && now.Before(closes) {
			today := closes.Sub(now)
			if left <= today {
				t.Due = now.Add(left)
				return nil
			}
			left -= today
		}
		now = p.at(now.AddDate(0, 0, 1), p.Opens)
	}
	return ErrNeverOpen
}

// Late tells whether the ticket should have had its answer by now.
func (t Ticket) Late(clock Clock) bool {
	return clock.Now().After(t.Due)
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
