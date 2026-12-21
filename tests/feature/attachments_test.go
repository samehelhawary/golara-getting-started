package feature

import (
	"bytes"
	"fmt"
	stdimage "image"
	"image/color"
	"image/png"
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
)

// photo is an upload holding a real PNG: the checks read the content.
func photo(t *testing.T, name string) *gtest.File {
	t.Helper()
	img := stdimage.NewRGBA(stdimage.Rect(0, 0, 40, 30))
	for x := range 40 {
		img.Set(x, x%30, color.RGBA{R: 13, G: 59, B: 51, A: 255})
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return gtest.FakeFile(name, buf.Bytes())
}

// receipt is a small PDF.
func receipt() *gtest.File {
	return gtest.FakeFile("receipt.pdf", []byte("%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n"))
}

// newTicket is the form of a new ticket, with these files.
func newTicket(files ...*gtest.File) map[string]any {
	return map[string]any{
		"email": "ada.lovelace@example.com", "subject": "Brake pads worn after a week", "priority": "normal",
		"message": "The pads look like this after 80 km.", "files": files,
	}
}

func attachments(t *testing.T, app *gtest.App) []*models.Attachment {
	t.Helper()
	all, err := strata.Query[*models.Attachment](app.Context()).OrderBy(models.AttachmentColID).Get(app.Context())
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// A photo of the problem, next to the ticket, and the message with it.
func TestAPhotoGoesWithTheNewTicket(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	disk := gtest.FakeStorage(app, "local")

	app.Post("/tickets", newTicket(photo(t, "brake pads.png"), receipt())).
		AssertSessionHasNoErrors().AssertRedirect("/tickets/create")

	reply, err := strata.Query[*models.Reply](app.Context()).FirstOrFail(app.Context())
	if err != nil {
		t.Fatal(err)
	}
	if reply.Body != "The pads look like this after 80 km." {
		t.Errorf("the first message is %q", reply.Body)
	}
	files := attachments(t, app)
	if len(files) != 2 {
		t.Fatalf("%d attachments, want 2", len(files))
	}
	for _, f := range files {
		disk.AssertExists(t, f.Path)
		if *f.ReplyID != reply.ID {
			t.Errorf("%s belongs to reply %d", f.Name, *f.ReplyID)
		}
	}
	disk.AssertCount(t, fmt.Sprintf("tickets/%d", reply.TicketID), 2)
	if files[0].Name != "brake pads.png" || files[0].MimeType != "image/png" || files[1].MimeType != "application/pdf" {
		t.Errorf("saved %s %s, %s %s", files[0].Name, files[0].MimeType, files[1].Name, files[1].MimeType)
	}
}

// The content decides, not the name; and there are limits.
func TestOnlyPhotosAndPDFsAreAccepted(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	disk := gtest.FakeStorage(app, "local")

	program := gtest.FakeFile("photo.jpg", append([]byte("MZ\x90\x00\x03\x00\x00\x00"), make([]byte, 200)...))
	app.Post("/tickets", newTicket(program)).
		AssertSessionHasErrors(map[string]any{"files.0": "Send a photo (JPG, PNG or WebP) or a PDF."})
	app.Get("/tickets/create").AssertSee("Send a photo (JPG, PNG or WebP) or a PDF.")

	app.Post("/tickets", newTicket(photo(t, "a.png"), photo(t, "b.png"), photo(t, "c.png"), photo(t, "d.png"))).
		AssertSessionHasErrors(map[string]any{"files": "Send at most 3 files."})

	big := gtest.FakeFileSized("big.pdf", 6*1024)
	app.Post("/tickets", newTicket(big)).AssertSessionHasErrors("files.0")

	app.AssertDatabaseCount("tickets", 0)
	disk.AssertCount(t, "tickets", 0)
}

// The customer and the team see a ticket's files; other customers don't.
func TestFilesAreForTheTicketsPeople(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeStorage(app, "local")
	app.Seed("StorySeeder")
	ada := customerAccount(t, app, "ada.lovelace@example.com")
	mary := customerAccount(t, app, "mary.jackson@example.com")
	bent := ticketURL(t, app, "Front wheel arrived bent")

	app.ActingAs(ada).Post(bent+"/replies", map[string]any{"message": "This is the wheel.", "files": []*gtest.File{photo(t, "wheel.png")}}).
		AssertSessionHasNoErrors().AssertRedirect(bent)
	file := fmt.Sprintf("/attachments/%d", attachments(t, app)[0].ID)
	app.Get(bent).AssertSee("This is the wheel.", file)
	app.Get(file).AssertOk().AssertHeader("Content-Type", "image/png")

	app.ActingAs(mary).Get(file).AssertForbidden()
	signIn(t, app)
	app.Get(file).AssertOk()
}

// The team may delete a file; the row and the file go.
func TestTheTeamDeletesAFile(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	disk := gtest.FakeStorage(app, "local")
	app.Post("/tickets", newTicket(receipt()))
	saved := attachments(t, app)[0]
	file := fmt.Sprintf("/attachments/%d", saved.ID)

	app.ActingAs(customerAccount(t, app, "ada.lovelace@example.com")).Delete(file, nil).AssertForbidden()

	signIn(t, app)
	app.Get(file).AssertOk().AssertHeader("Content-Disposition", `attachment; filename=receipt.pdf`)
	app.Delete(file, nil).AssertRedirect(fmt.Sprintf("/tickets/%d", saved.TicketID))
	app.AssertDatabaseMissing("attachments", map[string]any{"id": saved.ID})
	disk.AssertMissing(t, saved.Path)
}

// Three files of almost 5 MB fit in one request; more is refused before
// any check runs, with the "too big" page.
func TestThreeBigFilesFitInOneRequest(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeStorage(app, "local")
	pdf := func(name string, kb int) *gtest.File {
		return gtest.FakeFile(name, append([]byte("%PDF-1.4\n"), make([]byte, kb*1024)...))
	}
	app.Post("/tickets", newTicket(pdf("a.pdf", 4900), pdf("b.pdf", 4900), pdf("c.pdf", 4900))).
		AssertSessionHasNoErrors().AssertRedirect("/tickets/create")
	app.AssertDatabaseCount("attachments", 3)

	app.Post("/tickets", newTicket(pdf("a.pdf", 6000), pdf("b.pdf", 6000), pdf("c.pdf", 6000))).
		AssertStatus(413).AssertSee("Those files are too big together")
}
