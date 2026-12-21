package events

// TicketSolved says a ticket was just solved (episode 62): its status
// became "solved". Like TicketOpened it carries only the number.
type TicketSolved struct {
	TicketID int64 `json:"ticket_id"`
}

// ShouldDispatchAfterCommit: a save inside a transaction that is rolled
// back solved nothing.
func (TicketSolved) ShouldDispatchAfterCommit() {}
