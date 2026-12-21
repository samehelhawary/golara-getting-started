package notifications

import (
	"context"
	"fmt"

	"github.com/samehelhawary/golara-framework/notify"

	"helpdesk/app/models"
)

func init() { notify.Register[RefundAsked]("notifications.refund-asked") }

// RefundAsked tells a manager that an agent asks to refund a customer, and
// waits for their decision: in the bell, and by mail (episode 57).
type RefundAsked struct {
	Ticket  int64  `json:"ticket"`
	Subject string `json:"subject"`
	Agent   string `json:"agent"`
	Amount  string `json:"amount"` // "45.00 €"
	Reason  string `json:"reason"`
	Link    string `json:"link"` // the ticket's page, where they decide
	// Reminder: nobody decided yet, a day or two later (episode 58).
	Reminder bool `json:"reminder"`
}

// ShouldQueue: notify.Send queues it, one job per channel.
func (RefundAsked) ShouldQueue() {}

// ViaConnections: the bell's row is written at once; the mail goes on the
// queue.
func (RefundAsked) ViaConnections() map[string]string {
	return map[string]string{notify.Database: "sync"}
}

// Via returns the bell and mail.
func (RefundAsked) Via(ctx context.Context, notifiable any) []string {
	return []string{notify.Database, notify.Mail}
}

// ToMail returns the mail to the manager.
func (n RefundAsked) ToMail(ctx context.Context, notifiable any) (notify.MailContent, error) {
	greeting := "Hello,"
	if m, ok := notifiable.(*models.User); ok {
		greeting = "Hello " + m.Name + ","
	}
	subject := fmt.Sprintf("A refund of %s waits for you", n.Amount)
	if n.Reminder {
		subject = "Reminder: " + subject
	}
	return notify.NewMail().
		WithSubject(subject).
		WithGreeting(greeting).
		Line(fmt.Sprintf("%s asks to refund %s on ticket %d, %q:", n.Agent, n.Amount, n.Ticket, n.Subject)).
		Line("“"+n.Reason+"”").
		Action("Decide on the ticket", n.Link).
		WithSalutation("Porter"), nil
}

// ToArray returns what the bell shows.
func (n RefundAsked) ToArray(ctx context.Context, notifiable any) (map[string]any, error) {
	return map[string]any{"ticket": n.Ticket, "subject": n.Subject, "agent": n.Agent, "amount": n.Amount, "reason": n.Reason, "link": n.Link, "reminder": n.Reminder}, nil
}

// DatabaseType is the name in the row's type column.
func (RefundAsked) DatabaseType(notifiable any) string { return "refund-asked" }
