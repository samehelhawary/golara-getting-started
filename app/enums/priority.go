package enums

import "helpdesk/app/deadline"

// Priority says how soon a ticket needs its first answer.
type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityNormal Priority = "normal"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"
)

// Priorities are all cases, from the least to the most urgent.
var Priorities = []Priority{PriorityLow, PriorityNormal, PriorityHigh, PriorityUrgent}

// Label is what people read: "Urgent".
func (p Priority) Label() string {
	if p == "" {
		return ""
	}
	return string(p[0]-'a'+'A') + string(p[1:])
}

// Hours is how many working hours the shop has to answer.
func (p Priority) Hours() (int, error) { return deadline.Default.Hours(string(p)) }
