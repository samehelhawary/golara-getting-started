package mail

import (
	"fmt"

	"github.com/samehelhawary/golara-framework/mail"
)

func init() { mail.Register[WaitingReminder]("mail.WaitingReminder") }

// WaitingReminder tells a customer that their ticket waits for their
// answer, and when it closes without one (episode 74).
type WaitingReminder struct {
	Number  int64  `json:"number"`
	Subject string `json:"subject"`
	Name    string `json:"name"`
	Closes  string `json:"closes"` // "Monday 4 January"
	Link    string `json:"link"`   // the signed link to follow the ticket
}

// Envelope returns the message envelope.
func (m WaitingReminder) Envelope() mail.Envelope {
	return mail.Envelope{Subject: fmt.Sprintf("Ticket %d waits for your answer: %s", m.Number, m.Subject)}
}

// Content returns the message content definition.
func (m WaitingReminder) Content() mail.Content {
	return mail.Content{Markdown: mail.View("mail.waiting-reminder", map[string]any{
		"number": m.Number, "subject": m.Subject, "name": m.Name, "closes": m.Closes, "link": m.Link,
	})}
}

// Attachments returns the attachments for the message: none.
func (WaitingReminder) Attachments() []mail.Attachment { return nil }
