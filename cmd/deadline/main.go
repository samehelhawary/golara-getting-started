// Command deadline prints how long we have to answer a ticket:
//
//	golara dock go run ./cmd/deadline urgent
package main

import (
	"fmt"
	"os"

	"helpdesk/app/deadline"
)

func main() {
	priority := "normal"
	if len(os.Args) > 1 {
		priority = os.Args[1]
	}

	hours := deadline.Hours(priority)
	fmt.Println("Priority", priority, "gets an answer within", hours, "working hours")
}
