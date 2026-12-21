package feature

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
)

// followLink sends a ticket as a guest and returns the link the form page
// shows for it.
func followLink(t *testing.T, app *gtest.App) string {
	t.Helper()
	r := app.Post("/tickets", newTicket(photo(t, "brake pads.png"), receipt())).
		AssertSessionHasNoErrors().AssertSessionHas("ticket_link")
	link, _ := r.SessionData()["ticket_link"].(string)
	if !strings.Contains(link, "/follow?expires=") || !strings.Contains(link, "&signature=") {
		t.Fatalf("the link is %q", link)
	}
	app.Get("/tickets/create").AssertSee("Keep this link to follow your ticket")
	return link
}

// A customer without an account follows the ticket with its signed link:
// the conversation and the files, but no reply form.
func TestAGuestFollowsTheTicketWithItsLink(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeStorage(app, "")
	link := followLink(t, app)

	app.Get(link).AssertOk().
		AssertSee("Brake pads worn after a week", "The pads look like this after 80 km.", "brake pads.png", "receipt.pdf").
		AssertDontSee(`name="message"`)
	// Without the signature, or with another ticket's number: 403.
	u, _ := url.Parse(link)
	app.Get(u.Path).AssertForbidden()
	app.Post("/tickets", newTicket()).AssertSessionHasNoErrors()
	app.Get(strings.Replace(link, "/tickets/1/", "/tickets/2/", 1)).AssertForbidden()
}

// The link stops working after 30 days.
func TestTheLinkWorksFor30Days(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeStorage(app, "")
	link := followLink(t, app)
	app.Travel(29 * 24 * time.Hour)
	app.Get(link).AssertOk()
	app.Travel(2 * 24 * time.Hour)
	app.Get(link).AssertForbidden()
}

// A customer who is signed in has their tickets on the dashboard: no link.
func TestNoLinkForSignedInCustomers(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeStorage(app, "")
	app.ActingAs(customerAccount(t, app, "ada.lovelace@example.com")).Post("/tickets", newTicket()).
		AssertSessionHasNoErrors().AssertSessionMissing("ticket_link")
}

// Each file comes from the disk it was sent to: the photos sent before S3
// are still on the local disk.
func TestOldFilesStayOnTheirDisk(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), gtest.Config("filesystems.default", "public"))
	local, public := gtest.FakeStorage(app, "local"), gtest.FakeStorage(app, "public")
	app.Post("/tickets", newTicket(photo(t, "new.png"))).AssertSessionHasNoErrors()
	files := attachments(t, app)
	if files[0].Disk != "public" {
		t.Fatalf("the new file is on %q", files[0].Disk)
	}
	public.AssertExists(t, files[0].Path)
	if err := local.Put(app.Context(), "tickets/1/old.png", strings.NewReader("old")); err != nil {
		t.Fatal(err)
	}
	old := &models.Attachment{TicketID: 1, Disk: "local", Name: "old.png", Path: "tickets/1/old.png", MimeType: "image/png", Size: 3}
	if err := strata.Save(app.Context(), old); err != nil {
		t.Fatal(err)
	}
	signIn(t, app)
	app.Get(fmt.Sprintf("/attachments/%d", old.ID)).AssertOk().AssertContent("old")
	app.Get(fmt.Sprintf("/attachments/%d", files[0].ID)).AssertOk()
}
