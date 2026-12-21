package events

// TicketOpened says a ticket came in: from the help centre, the API or an
// agent. It carries only the number; the listeners load what they need,
// also on the queue, where the event travels as JSON.
type TicketOpened struct {
	TicketID int64 `json:"ticket_id"`
}

// ShouldDispatchAfterCommit: desk.OpenTicket dispatches the event inside
// its transaction. The listeners hear it once the ticket is really saved,
// and never when it isn't: a worker could otherwise look for a ticket that
// isn't committed yet.
func (TicketOpened) ShouldDispatchAfterCommit() {}
