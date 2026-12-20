// Package example holds tickets to build the pages with, until the help
// desk has a database.
package example

import "iter"

// Ticket is one ticket of a customer.
type Ticket struct {
	Number   int    `json:"number"`
	Subject  string `json:"subject"`
	Customer string `json:"customer"`
	Priority string `json:"priority"`
	Status   string `json:"status"`
}

// Tickets are the tickets of Northlight Bikes today.
var Tickets = []Ticket{
	{1048, "Front wheel arrived bent", "Ada Lovelace", "urgent", "open"},
	{1047, "Which size for a 12-year-old?", "Dorothy Vaughan", "low", "new"},
	{1046, "Change the delivery address", "Katherine Johnson", "normal", "new"},
	{1042, "Brakes don't hold after the repair", "Mary Jackson", "urgent", "open"},
	{1041, "Is the red frame coming back?", "Joan Clarke", "normal", "waiting"},
}

// Find returns the ticket with this number, and whether there is one.
func Find(number int) (Ticket, bool) {
	for _, t := range Tickets {
		if t.Number == number {
			return t, true
		}
	}
	return Ticket{}, false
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
