package desk

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/events"
)

// TakenChannel is the Redis channel where every take is announced.
// Channel names get no prefix.
const TakenChannel = "porter.taken"

// Taken is the message on TakenChannel.
type Taken struct {
	events.TicketTaken
	Today int64 `json:"today"` // the agent's takes today, this one included
}

// AnnounceTake counts the agent's takes today, and publishes the take.
func AnnounceTake(ctx context.Context, e events.TicketTaken) error {
	conn, err := foundation.FromContext(ctx).Redis().Connection()
	if err != nil {
		return err
	}
	key := conn.Key("taken:" + chrono.Now(ctx).Format("2006-01-02") + ":" + strconv.FormatInt(e.AgentID, 10))

	// Two commands, one round trip. The counter goes away after two days.
	var today *goredis.IntCmd
	if _, err := conn.Pipelined(ctx, func(pipe goredis.Pipeliner) error {
		today = pipe.Incr(ctx, key)
		pipe.Expire(ctx, key, 48*time.Hour)
		return nil
	}); err != nil {
		return err
	}

	message, err := json.Marshal(Taken{TicketTaken: e, Today: today.Val()})
	if err != nil {
		return err
	}
	return conn.Publish(ctx, TakenChannel, message).Err()
}
