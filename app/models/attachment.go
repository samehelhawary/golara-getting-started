package models

import (
	"fmt"
	"strings"

	"github.com/samehelhawary/golara-framework/database/strata"
)

// Attachment is a file sent with a ticket or a reply: a photo of the
// problem, a receipt. The file is on the private "local" disk; the row
// says where, and what the customer called it.
//
//golara:model
type Attachment struct {
	strata.IDModel
	TicketID int64  `db:"ticket_id"`
	ReplyID  *int64 `db:"reply_id"`
	Name     string `db:"name"`
	Path     string `db:"path"`
	MimeType string `db:"mime_type"`
	Size     int64  `db:"size"`

	Ticket *Ticket `rel:"belongsTo"`
	Reply  *Reply  `rel:"belongsTo"`
}

// IsImage reports whether the page can show the file as a picture.
func (a *Attachment) IsImage() bool { return strings.HasPrefix(a.MimeType, "image/") }

// HumanSize is the size for people: "840 KB", "2.4 MB".
func (a *Attachment) HumanSize() string {
	switch {
	case a.Size >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(a.Size)/(1<<20))
	case a.Size >= 1<<10:
		return fmt.Sprintf("%d KB", a.Size>>10)
	}
	return fmt.Sprintf("%d bytes", a.Size)
}
