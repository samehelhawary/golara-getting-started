package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/samehelhawary/golara-framework/console"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/redis"

	"helpdesk/app/desk"
)

// WatchTakes prints every take as it happens, until Ctrl+C: it subscribes
// to the Redis channel desk.AnnounceTake publishes on.
type WatchTakes struct{}

// Signature is the name of the command.
func (WatchTakes) Signature() string { return "tickets:watch" }

// Description is what the command does, in the list of commands.
func (WatchTakes) Description() string { return "Print each ticket an agent takes, as it happens" }

// Handle listens until the command is stopped.
func (WatchTakes) Handle(ctx context.Context, io *console.IO) error {
	conn, err := foundation.FromContext(ctx).Redis().Connection()
	if err != nil {
		return err
	}
	io.Info("Watching for takes. Press Ctrl+C to stop.")
	err = conn.Subscribe(ctx, func(m redis.Message) {
		var t desk.Taken
		if err := json.Unmarshal([]byte(m.Payload), &t); err != nil {
			io.Line("A message that isn't a take: "+m.Payload, "error")
			return
		}
		io.Line(fmt.Sprintf("%s took ticket %d (%d today)", t.Agent, t.TicketID, t.Today))
	}, desk.TakenChannel)
	if errors.Is(err, context.Canceled) {
		return nil // Ctrl+C
	}
	return err
}
