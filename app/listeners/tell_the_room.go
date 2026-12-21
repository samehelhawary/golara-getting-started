package listeners

import (
	"context"

	"helpdesk/app/desk"
	"helpdesk/app/enums"
	"helpdesk/app/events"
)

// TellTheRoom posts urgent tickets in the team's chat room.
type TellTheRoom struct{}

// ShouldQueue: the chat tool is called by the worker.
func (TellTheRoom) ShouldQueue() {}

// Handle posts the ticket, if it is urgent.
func (TellTheRoom) Handle(ctx context.Context, event events.TicketOpened) error {
	ticket, err := desk.FindOpened(ctx, event.TicketID)
	if err != nil || ticket == nil || ticket.Priority != enums.PriorityUrgent {
		return err
	}
	return desk.TellTheRoom(ctx, ticket)
}
