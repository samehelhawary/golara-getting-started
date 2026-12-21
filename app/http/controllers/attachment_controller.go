package controllers

import (
	"github.com/samehelhawary/golara-framework/auth/gate"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"

	"helpdesk/app/desk"
	"helpdesk/app/models"
)

// AttachmentController sends and deletes the files of tickets. The files
// have no URL of their own: every request comes here, and the ticket's
// policy decides.
type AttachmentController struct{ Controller }

// Show sends a file: GET /attachments/7. A photo opens in the browser;
// anything else downloads, under the name the customer gave it.
func (AttachmentController) Show(c *http.Ctx) error {
	a, err := attachmentOf(c, "view")
	if err != nil {
		return err
	}
	disk, err := desk.DiskOf(a)
	if err != nil {
		return err
	}
	// On S3 the browser fetches the file from S3, with a link that works
	// for five minutes: the file doesn't pass through our server.
	if desk.OnS3(disk) {
		link, err := desk.FileLink(c, a)
		if err != nil {
			return err
		}
		return routing.Redirect(c).Away(link).Send()
	}
	if a.IsImage() {
		return disk.Serve(c, a.Path, a.Name, nil)
	}
	return disk.Download(c, a.Path, a.Name, nil)
}

// Destroy deletes a file and its row: DELETE /attachments/7. Only the team
// may: the "update" ability of the ticket.
func (AttachmentController) Destroy(c *http.Ctx) error {
	a, err := attachmentOf(c, "update")
	if err != nil {
		return err
	}
	if err := strata.Delete(c, a); err != nil {
		return err
	}
	disk, err := desk.DiskOf(a)
	if err != nil {
		return err
	}
	if err := disk.Delete(c, a.Path); err != nil {
		return err
	}
	return routing.Redirect(c).Route("tickets.show", a.TicketID).With("status", "The file "+a.Name+" is deleted.").Send()
}

// attachmentOf is the attachment of the route, once the gate allows the
// ability on its ticket; 403 otherwise.
func attachmentOf(c *http.Ctx, ability string) (*models.Attachment, error) {
	a, _ := routebind.Get[*models.Attachment](c, "attachment")
	if err := strata.Load(c, a, models.AttachmentRel.Ticket); err != nil {
		return nil, err
	}
	if err := gate.Authorize(c, ability, a.Ticket); err != nil {
		return nil, err
	}
	return a, nil
}
