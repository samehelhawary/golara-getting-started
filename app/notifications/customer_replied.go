package notifications

import (
	"context"
	"fmt"

	"github.com/samehelhawary/golara-framework/notify"

	"helpdesk/app/models"
	"helpdesk/app/notifications/chat"
)

// The queue rebuilds the notification and the agent it goes to, so both
// are registered: the notification by name, the agent by the User model.
func init() {
	notify.Register[CustomerReplied]("notifications.customer-replied")
	notify.RegisterNotifiable[*models.User]()
}

// CustomerReplied tells an agent that the customer answered one of their
// tickets: in the bell, and by mail. It is stored as JSON on its way, so
// what it shows is in exported fields.
type CustomerReplied struct {
	Ticket   int64  `json:"ticket"`
	Subject  string `json:"subject"`
	Customer string `json:"customer"`
	Excerpt  string `json:"excerpt"` // the start of the answer
	Link     string `json:"link"`    // the ticket's page
}

// ShouldQueue: notify.Send queues it, one job per channel.
func (CustomerReplied) ShouldQueue() {}

// ViaConnections: the bell's row is written at once ("sync"), the mail
// goes right after the response ("deferred"), as in episode 41.
func (CustomerReplied) ViaConnections() map[string]string {
	return map[string]string{notify.Database: "sync", notify.Mail: "deferred", chat.Name: "deferred"}
}

// Via returns the notification's delivery channels: the bell and mail,
// and the agent's own chat room when they have one (episode 43).
func (CustomerReplied) Via(ctx context.Context, notifiable any) []string {
	if agent, ok := notifiable.(*models.User); ok && agent.ChatWebhookURL != nil {
		return []string{notify.Database, notify.Mail, chat.Name}
	}
	return []string{notify.Database, notify.Mail}
}

// ToChat is the news in the agent's chat room.
func (n CustomerReplied) ToChat(ctx context.Context, notifiable any) (chat.Message, error) {
	return chat.Message{Text: fmt.Sprintf("%s answered ticket %d, %q:\n“%s”\n%s", n.Customer, n.Ticket, n.Subject, n.Excerpt, n.Link)}, nil
}

// ToMail returns the mail: Golara's notification mail, in Porter's theme.
func (n CustomerReplied) ToMail(ctx context.Context, notifiable any) (notify.MailContent, error) {
	greeting := "Hello,"
	if agent, ok := notifiable.(*models.User); ok {
		greeting = "Hello " + agent.Name + ","
	}
	return notify.NewMail().
		WithSubject(fmt.Sprintf("%s answered ticket %d", n.Customer, n.Ticket)).
		WithGreeting(greeting).
		Line(fmt.Sprintf("%s answered your ticket %d, %q:", n.Customer, n.Ticket, n.Subject)).
		Line("“"+n.Excerpt+"”").
		Action("Open the ticket", n.Link).
		WithSalutation("Porter"), nil
}

// ToArray returns what the bell shows, stored as JSON in the row.
func (n CustomerReplied) ToArray(ctx context.Context, notifiable any) (map[string]any, error) {
	return map[string]any{"ticket": n.Ticket, "subject": n.Subject, "customer": n.Customer, "excerpt": n.Excerpt, "link": n.Link}, nil
}

// DatabaseType is the name stored in the row's type column: a name of our
// own, so renaming the Go type doesn't orphan old rows.
func (CustomerReplied) DatabaseType(notifiable any) string { return "customer-replied" }
