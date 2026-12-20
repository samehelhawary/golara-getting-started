// Command deadline prints when two example tickets are due:
//
//	golara dock go run ./cmd/deadline
package main

import (
	"fmt"
	"time"

	"helpdesk/app/deadline"
)

func main() {
	monday := time.Date(2026, time.December, 21, 9, 0, 0, 0, time.UTC)

	brakes := deadline.Ticket{Subject: "My brakes do not work", Priority: "urgent", Created: monday}
	invoice := deadline.Ticket{Subject: "A copy of my invoice", Priority: "normal", Created: monday}

	deadline.Default.SetDue(&brakes)
	deadline.Default.SetDue(&invoice)

	show(brakes)
	show(invoice)
}

func show(t deadline.Ticket) {
	fmt.Printf("%-24s due %s\n", t.Subject, t.Due.Format("Mon 2 Jan 15:04"))
}
