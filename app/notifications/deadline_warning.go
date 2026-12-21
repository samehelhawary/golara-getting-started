package notifications

import (
	"context"
	"fmt"

	"github.com/samehelhawary/golara-framework/notify"

	"helpdesk/app/models"
	"helpdesk/app/notifications/chat"
)

func init() { notify.Register[DeadlineWarning]("notifications.deadline-warning") }

// DeadlineWarning tells an agent that one of their tickets is due soon, or
// late: in the bell, and in their chat room when they have one. The
// scheduler sends it (desk.WarnDeadlines).
type DeadlineWarning struct {
	Ticket  int64  `json:"ticket"`
	Subject string `json:"subject"`
	Due     string `json:"due"`  // "10:30"
	Late    bool   `json:"late"` // false: due within half an hour
	Link    string `json:"link"`
}

// ShouldQueue: the chat message goes through the worker; the bell's row is
// written at once.
func (DeadlineWarning) ShouldQueue() {}

// ViaConnections: the bell at once.
func (DeadlineWarning) ViaConnections() map[string]string {
	return map[string]string{notify.Database: "sync"}
}

// Via returns the bell, and the agent's chat room when they have one.
func (DeadlineWarning) Via(ctx context.Context, notifiable any) []string {
	if agent, ok := notifiable.(*models.User); ok && agent.ChatWebhookURL.Get() != nil {
		return []string{notify.Database, chat.Name}
	}
	return []string{notify.Database}
}

// Headline is the warning in a few words.
func (n DeadlineWarning) Headline() string {
	if n.Late {
		return fmt.Sprintf("Ticket %d is late", n.Ticket)
	}
	return fmt.Sprintf("Ticket %d is due at %s", n.Ticket, n.Due)
}

// ToChat is the warning in the agent's chat room: brass when it's soon,
// red when it's late.
func (n DeadlineWarning) ToChat(ctx context.Context, notifiable any) (chat.Message, error) {
	color := "warning"
	if n.Late {
		color = "danger"
	}
	return chat.Message{Text: fmt.Sprintf("%s: %q\n%s", n.Headline(), n.Subject, n.Link), Color: color}, nil
}

// ToArray returns what the bell shows.
func (n DeadlineWarning) ToArray(ctx context.Context, notifiable any) (map[string]any, error) {
	return map[string]any{"ticket": n.Ticket, "subject": n.Subject, "due": n.Due, "late": n.Late, "headline": n.Headline(), "link": n.Link}, nil
}

// DatabaseType is the name stored in the row's type column.
func (DeadlineWarning) DatabaseType(notifiable any) string { return "deadline-warning" }
