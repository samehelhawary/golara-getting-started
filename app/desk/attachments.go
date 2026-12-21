package desk

import (
	"context"
	"fmt"
	"mime"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/filesystem"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/models"
)

// LinkLife is how long a link to a file works.
const LinkLife = 5 * time.Minute

// FollowLinkLife is how long the signed link to a ticket works, for a
// customer without an account.
const FollowLinkLife = 30 * 24 * time.Hour

// Disk is where new attachments go: the default disk, FILESYSTEM_DISK.
// That is S3 in .env, and the private "local" disk (storage/app/private)
// in a clone without S3. Either way nothing on it has a public address.
func Disk() (*filesystem.Adapter, error) { return filesystem.Drive() }

// DiskOf is the disk a's file is on. Changing FILESYSTEM_DISK moves no
// files: the older ones are still where they were sent.
func DiskOf(a *models.Attachment) (*filesystem.Adapter, error) { return filesystem.Drive(a.Disk) }

// OnS3 reports whether disk keeps its files on S3: browsers then fetch
// them from S3 itself, with a temporary link.
func OnS3(disk *filesystem.Adapter) bool { return disk.Config()["driver"] == "s3" }

// FileLink is a link to a file that works for LinkLife, without signing
// in: a presigned S3 URL, or a signed route of the local disk. A photo
// opens in the browser; anything else downloads under its own name.
func FileLink(ctx context.Context, a *models.Attachment) (string, error) {
	disk, err := DiskOf(a)
	if err != nil {
		return "", err
	}
	how := "attachment"
	if a.IsImage() {
		how = "inline"
	}
	return disk.TemporaryURL(ctx, a.Path, chrono.Now(ctx).Add(LinkLife),
		filesystem.WithURLParam("ResponseContentDisposition", mime.FormatMediaType(how, map[string]string{"filename": a.Name})))
}

// Attach stores files in the ticket's folder on the attachment disk, under
// random names, and saves a row for each with the customer's own name for
// it. Files sent with a reply belong to the reply too (reply may be nil).
func Attach(ctx context.Context, ticket *models.Ticket, reply *models.Reply, files []*http.UploadedFile) ([]*models.Attachment, error) {
	disk, err := Disk()
	if err != nil {
		return nil, err
	}
	saved := make([]*models.Attachment, 0, len(files))
	for _, f := range files {
		path, err := disk.PutFile(ctx, fmt.Sprintf("tickets/%d", ticket.ID), f)
		if err != nil {
			return saved, err
		}
		a := &models.Attachment{TicketID: ticket.ID, Disk: disk.Name(), Name: f.ClientName(), Path: path, MimeType: f.MimeType(), Size: f.Size()}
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
