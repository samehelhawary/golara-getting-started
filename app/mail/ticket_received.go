package mail

import (
	"fmt"

	"github.com/samehelhawary/golara-framework/mail"
)

// The registration names the type for the queue worker, which decodes a
// queued mailable from JSON: mail.To(user).Queue needs it, Send does not.
func init() { mail.Register[TicketReceived]("mail.TicketReceived") }

// TicketReceived tells a customer that their ticket arrived, when it will
// be answered, and how to follow it. A queued mail is stored as JSON, so
// it keeps what it shows in exported fields, not the ticket itself.
type TicketReceived struct {
	Number  int64  `json:"number"`
	Subject string `json:"subject"`
	Name    string `json:"name"`
	Due     string `json:"due"`  // "Mon 21 Dec 15:30"
	Link    string `json:"link"` // the signed link to follow the ticket
}

// Envelope returns the message envelope: the subject carries the number,
// so the customer finds the mail again.
func (m TicketReceived) Envelope() mail.Envelope {
	return mail.Envelope{Subject: fmt.Sprintf("We got your ticket %d: %s", m.Number, m.Subject)}
}

// Content returns the message content definition.
func (m TicketReceived) Content() mail.Content {
	return mail.Content{Markdown: mail.View("mail.ticket-received", map[string]any{
		"number": m.Number, "subject": m.Subject, "name": m.Name, "due": m.Due, "link": m.Link,
	})}
}

// Attachments returns the attachments for the message: none. Porter's
// logo goes inside the mail from the mail header (views/mail.go).
func (TicketReceived) Attachments() []mail.Attachment {
	return nil
}
