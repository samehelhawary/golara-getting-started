package controllers

import (
	"time"

	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/desk"
)

// NumbersEvery is how often the stream looks at the desk's numbers. They
// come from the cache, which every saved ticket clears (episode 51), so a
// look costs almost nothing.
var NumbersEvery = 2 * time.Second

// DeskNumbers streams the desk's three numbers as server-sent events
// (episode 53): now, then each time they change, until the page is closed.
// GET /tickets/numbers.
type DeskNumbers struct{}

// Handle streams the numbers.
func (DeskNumbers) Handle(c *http.Ctx) error {
	tick := time.NewTicker(NumbersEvery)
	defer tick.Stop()
	return c.EventStream(func(send func(http.Event) error) error {
		var last *desk.Numbers
		for {
			numbers, err := desk.CachedNumbers(c, chrono.Now(c))
			if err != nil {
				if c.Err() != nil {
					return nil // the page was closed during the query
				}
				return err
			}
			if last == nil || numbers != *last {
				// Retry: after a lost connection, the browser tries again
				// in two seconds, and gets the numbers of that moment.
				if err := send(http.Event{Event: "numbers", Data: numbers, Retry: 2 * time.Second}); err != nil {
					return nil // the page was closed
				}
				last = &numbers
			}
			select {
			case <-tick.C:
			case <-c.Done():
				return nil
			}
		}
	})
}
