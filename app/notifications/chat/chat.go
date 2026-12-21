// Package chat is a notification channel for the team's chat tool: it
// posts a message as JSON to a room's webhook, the way Slack's and most
// chat tools' incoming webhooks take it.
package chat

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/http/client"
	"github.com/samehelhawary/golara-framework/notify"
)

// Name is the channel's name in a notification's Via.
const Name = "chat"

// Message is what the channel posts.
type Message struct {
	Text  string `json:"text"`
	Color string `json:"color,omitempty"` // "danger", "warning" or "good"
}

// Notification is what the channel needs from a notification.
type Notification interface {
	ToChat(ctx context.Context, notifiable any) (Message, error)
}

// Channel posts notifications to the webhook their notifiable routes
// "chat" to: a user's own room, or the team's room when sent on demand.
type Channel struct {
	Timeout time.Duration
}

// Send posts one notification. No webhook: nothing to send.
func (ch Channel) Send(ctx context.Context, d notify.Delivery) (any, error) {
	n, ok := d.Notification.(Notification)
	if !ok {
		return nil, notify.ErrMissingMethod
	}
	url, _ := d.Route(ctx).(string)
	if url == "" {
		return nil, nil
	}
	msg, err := n.ToChat(ctx, d.Notifiable)
	if err != nil {
		return nil, err
	}
	// A busy chat tool (a 5xx) or a lost connection is tried again a
	// second later, three tries in all.
	resp, err := client.New().Timeout(ch.Timeout).Retry(3, time.Second).Post(ctx, url, msg)
	if err != nil {
		return nil, err
	}
	defer resp.Close()
	return resp.Status(), nil
}
