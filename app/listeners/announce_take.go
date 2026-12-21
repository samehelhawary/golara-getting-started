package listeners

import (
	"context"

	"helpdesk/app/desk"
	"helpdesk/app/events"
)

// AnnounceTake counts the take and tells whoever listens on Redis, such
// as "golara dock app tickets:watch".
type AnnounceTake struct{}

// ShouldQueue: the worker talks to Redis, not the agent's request.
func (AnnounceTake) ShouldQueue() {}

// Handle announces the take.
func (AnnounceTake) Handle(ctx context.Context, event events.TicketTaken) error {
	return desk.AnnounceTake(ctx, event)
}
