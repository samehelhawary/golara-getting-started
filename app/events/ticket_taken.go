package events

// TicketTaken says an agent took a ticket nobody had, with "Take this
// ticket" (episode 52). Only the winner of the race dispatches it.
type TicketTaken struct {
	TicketID int64  `json:"ticket_id"`
	AgentID  int64  `json:"agent_id"`
	Agent    string `json:"agent"`
}
