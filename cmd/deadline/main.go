// Command deadline prints example tickets, the most urgent one first:
//
//	golara dock go run ./cmd/deadline
package main

import (
	"fmt"
	"time"

	"helpdesk/app/deadline"
)

func main() {
	thursday := time.Date(2026, time.December, 24, 17, 0, 0, 0, time.UTC)

	tickets := []deadline.Ticket{
		{Subject: "When is my bike ready?", Priority: "low"},
		{Subject: "A copy of my invoice", Priority: "normal"},
		{Subject: "My brakes do not work", Priority: "urgent"},
		{Subject: "Wrong part in the box", Priority: "high"},
	}

	for i := range tickets {
		tickets[i].Created = thursday
		deadline.Default.SetDue(&tickets[i])
	}

	deadline.SortByDue(tickets)
	for _, t := range tickets {
		fmt.Printf("%-24s %-7s due %s\n", t.Subject, t.Priority, t.Due.Format("Mon 2 Jan 15:04"))
	}
}
