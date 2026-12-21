package notifications

import (
	"context"
	"fmt"
	"time"

	"github.com/samehelhawary/golara-framework/log"
	"github.com/samehelhawary/golara-framework/notify"
	"github.com/samehelhawary/golara-framework/queue"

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

// ShouldQueue: the worker calls the chat tool, so a slow chat never slows
// the customer down.
func (UrgentTicket) ShouldQueue() {}

// Options: when the chat tool is down, try again later: five attempts in
// about three minutes, each one cut off after 30 seconds. Backoff alone
// isn't enough: without Tries, a job gets one attempt.
func (UrgentTicket) Options() queue.Options {
	return queue.Options{
		Tries:   5,
		Backoff: []time.Duration{10 * time.Second, 30 * time.Second, time.Minute},
		Timeout: 30 * time.Second,
	}
}

// Failed runs once, when the last attempt has failed: the job is kept in
// failed_jobs, and queue:retry sends it again.
func (n UrgentTicket) Failed(ctx context.Context, err error) {
	log.Warn(ctx, "the team's room didn't hear about an urgent ticket", "ticket", n.Ticket, "error", err)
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
