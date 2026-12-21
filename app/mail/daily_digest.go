package mail

import (
	"fmt"

	"github.com/samehelhawary/golara-framework/mail"
	"github.com/samehelhawary/golara-framework/support/str"
)

// The registration names the type for the queue worker, which decodes a
// queued mailable from JSON.
func init() { mail.Register[DailyDigest]("mail.DailyDigest") }

// DailyDigest is an agent's morning mail: their tickets due today, how many
// are late, and yesterday's new tickets.
type DailyDigest struct {
	Name            string              `json:"name"`
	Day             string              `json:"day"`  // "Monday 21 December"
	Due             []map[string]string `json:"due"`  // the first DigestShows: number, subject, time, late ("yes" or "")
	More            int                 `json:"more"` // due today besides those
	Late            int                 `json:"late"`
	NewYesterday    int                 `json:"new_yesterday"`
	UrgentYesterday int                 `json:"urgent_yesterday"`
	Link            string              `json:"link"` // the desk
}

// DigestShows is how many tickets the mail lists; the rest are a number.
const DigestShows = 10

// Envelope returns the message envelope.
func (d DailyDigest) Envelope() mail.Envelope {
	subject := "Nothing due today"
	if n := len(d.Due) + d.More; n > 0 {
		subject = fmt.Sprintf("%d %s due today", n, str.Plural("ticket", n))
	}
	if d.Late > 0 {
		subject += fmt.Sprintf(", %d late", d.Late)
	}
	return mail.Envelope{Subject: "Good morning: " + subject}
}

// Content returns the message content definition.
func (d DailyDigest) Content() mail.Content {
	return mail.Content{Markdown: mail.View("mail.daily-digest", map[string]any{
		"name": d.Name, "day": d.Day, "due": d.Due, "more": d.More, "late": d.Late,
		"newYesterday": d.NewYesterday, "urgentYesterday": d.UrgentYesterday, "link": d.Link,
	})}
}

// Attachments returns the attachments for the message: none.
func (DailyDigest) Attachments() []mail.Attachment {
	return nil
}
