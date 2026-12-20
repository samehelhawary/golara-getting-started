// Package deadline works out when a ticket must have its first answer.
package deadline

// The shop is open from 8 to 18.
const (
	opens  = 8
	closes = 18
)

// Hours returns how many working hours we have to answer a ticket.
func Hours(priority string) int {
	switch priority {
	case "urgent":
		return 2
	case "high":
		return 8
	case "low":
		return 30
	default:
		return workday()
	}
}

// workday returns the hours of one working day.
func workday() int {
	return closes - opens
}
