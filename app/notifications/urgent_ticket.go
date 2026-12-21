package notifications

import (
	"context"
	"fmt"

	"github.com/samehelhawary/golara-framework/notify"

	"helpdesk/app/notifications/chat"
)

func init() { notify.Register[UrgentTicket]("notifications.urgent-ticket") }

// UrgentTicket tells the team's chat room about a new urgent ticket. It is
// sent on demand, to the room's webhook: the room isn't a user.
type UrgentTicket struct {
	Ticket   int64  `json:"ticket"`
	Subject  string `json:"subject"`
	Customer string `json:"customer"`
	Due      string `json:"due"`
	Link     string `json:"link"`
}

// ShouldQueue: the chat tool is called after the response ("deferred"),
// so a slow chat never slows the customer down.
func (UrgentTicket) ShouldQueue() {}

// ViaConnections names the connection of each channel.
func (UrgentTicket) ViaConnections() map[string]string {
	return map[string]string{chat.Name: "deferred"}
}

// Via returns the notification's delivery channels: our own chat channel.
func (UrgentTicket) Via(ctx context.Context, notifiable any) []string {
	return []string{chat.Name}
}

// ToChat is the message in the room, red because it's urgent.
func (n UrgentTicket) ToChat(ctx context.Context, notifiable any) (chat.Message, error) {
	return chat.Message{
		Text:  fmt.Sprintf("Urgent ticket %d from %s: %s\nAnswer by %s: %s", n.Ticket, n.Customer, n.Subject, n.Due, n.Link),
		Color: "danger",
	}, nil
}
