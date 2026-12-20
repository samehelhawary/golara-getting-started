// Command deadline prints when a ticket is due, and whether it is late:
//
//	golara dock go run ./cmd/deadline urgent
package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"helpdesk/app/deadline"
)

// wallClock is the real time.
type wallClock struct{}

func (wallClock) Now() time.Time { return time.Now() }

// stoppedClock always shows the same time.
type stoppedClock struct{ at time.Time }

func (c stoppedClock) Now() time.Time { return c.at }

func main() {
	ticket := deadline.Ticket{Subject: "My brakes do not work", Priority: "urgent", Created: time.Now()}
	if len(os.Args) > 1 {
		ticket.Priority = os.Args[1]
	}

	err := deadline.Default.SetDue(&ticket)
	if errors.Is(err, deadline.ErrUnknownPriority) {
		fmt.Println("Please check the ticket:", err)
		os.Exit(1)
	}
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	nextWeek := stoppedClock{at: time.Now().AddDate(0, 0, 7)}
	fmt.Println("Due:           ", ticket.Due.Format("Mon 2 Jan 15:04"))
	fmt.Println("Late now:      ", ticket.Late(wallClock{}))
	fmt.Println("Late next week:", ticket.Late(nextWeek))
}
