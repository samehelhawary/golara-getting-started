package events

import (
	"strconv"

	"github.com/samehelhawary/golara-framework/broadcast"
)

// TicketOpened says a ticket came in: from the help centre, the API or an
// agent. It carries only the number; the listeners load what they need,
// also on the queue, where the event travels as JSON.
type TicketOpened struct {
	TicketID int64 `json:"ticket_id"`
	ShopID   int64 `json:"shop_id"` // whose pages hear it (episode 69)
}

// ShouldDispatchAfterCommit: desk.OpenTicket dispatches the event inside
// its transaction. The listeners hear it once the ticket is really saved,
// and never when it isn't: a worker could otherwise look for a ticket that
// isn't committed yet.
func (TicketOpened) ShouldDispatchAfterCommit() {}

// BroadcastOn sends the event to every open tickets page, over the
// WebSocket server (episode 54). The channel is public: anyone who knows
// the address may listen, so the event says only the number. The page then
// asks for its list again, with the agent's own session.
//
// Each shop has its own channel, desk.1 and desk.2 (episode 69): the other
// shop's pages don't even hear that a ticket came in.
func (e TicketOpened) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("desk." + strconv.FormatInt(e.ShopID, 10))}
}

// BroadcastAs is the name the page listens for.
func (TicketOpened) BroadcastAs() string { return "ticket.opened" }
