// Package example holds tickets to build the pages with, until the help
// desk has a database.
package example

import (
	"fmt"
	"iter"
	"time"
)

// Ticket is one ticket of a customer.
type Ticket struct {
	Number   int       `json:"number"`
	Subject  string    `json:"subject"`
	Customer string    `json:"customer"`
	Priority string    `json:"priority"`
	Status   string    `json:"status"`
	Agent    string    `json:"agent"`
	Due      time.Time `json:"due"`
	Messages []Message `json:"messages"`
}

// Message is one message in the conversation of a ticket.
type Message struct {
	From   string `json:"from"`
	Text   string `json:"text"`
	Sent   string `json:"sent"`
	ByTeam bool   `json:"by_team"`
}

// Late tells whether the ticket should have had its answer by now.
func (t Ticket) Late() bool { return t.Left() < 0 }

// Left is the time until the ticket is due.
func (t Ticket) Left() time.Duration { return time.Until(t.Due) }

// Tickets are the tickets of Northlight Bikes today, the most urgent first.
var Tickets = []Ticket{
	{Number: 1042, Subject: "Brakes don't hold after the repair", Customer: "Mary Jackson", Priority: "urgent", Status: "open", Agent: "Grace Hopper", Due: in(-25 * time.Minute)},
	{Number: 1037, Subject: "Refund still not on my card", Customer: "Dorothy Vaughan", Priority: "high", Status: "open", Due: in(-10 * time.Minute)},
	{Number: 1048, Subject: "Front wheel arrived bent", Customer: "Ada Lovelace", Priority: "urgent", Status: "open", Agent: "Grace Hopper", Due: in(38 * time.Minute), Messages: []Message{
		{From: "Ada Lovelace", Sent: "12:58", Text: "Hi, my new Aurora 3 came today and the front wheel is bent. I wanted to ride it on Saturday. Can you help?"},
		{From: "Grace Hopper", Sent: "13:41", Text: "Sorry about that, Ada. I can send a new wheel today, or give you the money back for it. Which do you prefer?", ByTeam: true},
		{From: "Ada Lovelace", Sent: "14:18", Text: "The money, please. My local shop has one in stock."},
	}},
	{Number: 1046, Subject: "Change the delivery address", Customer: "Katherine Johnson", Priority: "normal", Status: "new", Agent: "Alan Turing", Due: in(130 * time.Minute)},
	{Number: 1041, Subject: "Is the red frame coming back?", Customer: "Jocelyn Bell", Priority: "normal", Status: "waiting", Agent: "Grace Hopper", Due: in(200 * time.Minute)},
	{Number: 1047, Subject: "Which size for a 12-year-old?", Customer: "Dorothy Vaughan", Priority: "low", Status: "new", Due: in(20 * time.Hour)},
}

// in gives the time after d, counted from the start of the app.
func in(d time.Duration) time.Time { return time.Now().Add(d).Truncate(time.Minute) }

// NotFoundError means that there is no ticket with this number.
type NotFoundError struct{ Number int }

func (e *NotFoundError) Error() string { return fmt.Sprintf("there is no ticket %d", e.Number) }

// Find returns the ticket with this number.
func Find(number int) (Ticket, error) {
	for _, t := range Tickets {
		if t.Number == number {
			return t, nil
		}
	}
	return Ticket{}, &NotFoundError{Number: number}
}

// Many gives n tickets, one after the other. Only one is in memory at a
// time.
func Many(n int) iter.Seq[Ticket] {
	return func(yield func(Ticket) bool) {
		for i := range n {
			t := Tickets[i%len(Tickets)]
			t.Number = i + 1
			if !yield(t) {
				return
			}
		}
	}
}

// Group is a part of the ticket list, such as "Late".
type Group struct {
	Name    string
	Late    bool
	Tickets []Ticket
}

// Groups puts the tickets in the parts of the list: late, in the next
// hour, later today, and tomorrow or later. Empty parts are left out.
func Groups(tickets []Ticket) []Group {
	groups := []Group{{Name: "Late", Late: true}, {Name: "In the next hour"}, {Name: "Later today"}, {Name: "Tomorrow or later"}}
	tomorrow := time.Now().Truncate(24*time.Hour).AddDate(0, 0, 1)
	for _, t := range tickets {
		switch {
		case t.Late():
			groups[0].Tickets = append(groups[0].Tickets, t)
		case t.Left() < time.Hour:
			groups[1].Tickets = append(groups[1].Tickets, t)
		case t.Due.Before(tomorrow):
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
