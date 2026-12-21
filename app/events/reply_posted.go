package events

import (
	"strconv"

	"github.com/samehelhawary/golara-framework/broadcast"
)

// ReplyPosted says a message was added to a ticket's conversation, by its
// customer or the team (episode 55).
type ReplyPosted struct {
	TicketID int64 `json:"ticket_id"`
	ReplyID  int64 `json:"reply_id"`
}

// BroadcastOn sends it on the ticket's private channel: only those who may
// view the ticket can listen (routes/channels.go). The pages then fetch
// the new message with their session.
func (e ReplyPosted) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private("tickets." + strconv.FormatInt(e.TicketID, 10))}
}

// BroadcastAs is the name the pages listen for.
func (ReplyPosted) BroadcastAs() string { return "reply.posted" }
