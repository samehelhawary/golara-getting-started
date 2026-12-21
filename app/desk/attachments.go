package desk

import (
	"context"
	"fmt"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/filesystem"
	"github.com/samehelhawary/golara-framework/http"

	"helpdesk/app/models"
)

// AttachmentDisk is where attachments are kept: the private "local" disk,
// storage/app/private. Nothing on it has a URL; files leave only through
// the attachment controller, which checks who asks.
const AttachmentDisk = "local"

// Attach stores files in the ticket's folder on the attachment disk, under
// random names, and saves a row for each with the customer's own name for
// it. Files sent with a reply belong to the reply too (reply may be nil).
func Attach(ctx context.Context, ticket *models.Ticket, reply *models.Reply, files []*http.UploadedFile) ([]*models.Attachment, error) {
	disk, err := filesystem.Drive(AttachmentDisk)
	if err != nil {
		return nil, err
	}
	saved := make([]*models.Attachment, 0, len(files))
	for _, f := range files {
		path, err := disk.PutFile(ctx, fmt.Sprintf("tickets/%d", ticket.ID), f)
		if err != nil {
			return saved, err
		}
		a := &models.Attachment{TicketID: ticket.ID, Name: f.ClientName(), Path: path, MimeType: f.MimeType(), Size: f.Size()}
		if reply != nil {
			a.ReplyID = &reply.ID
		}
		if err := strata.Save(ctx, a); err != nil {
			_ = disk.Delete(ctx, path) // no row, so no file either
			return saved, err
		}
		saved = append(saved, a)
	}
	return saved, nil
}
