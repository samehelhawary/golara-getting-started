package feature

import (
	"fmt"
	"strings"
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/mail"
	gtest "github.com/samehelhawary/golara-framework/testing"

	appmail "helpdesk/app/mail"
	"helpdesk/app/models"
	"helpdesk/bootstrap"
)

// Every new ticket mails its customer a confirmation, with the number and
// the link to follow it: listeners.SendTicketReceived, on the queue (which
// runs it at once in tests).
func TestANewTicketMailsItsConfirmation(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	mails := gtest.FakeMail(app)

	app.Post("/tickets", newTicket()).AssertSessionHasNoErrors().AssertRedirect("/tickets/create")

	ticket, _, err := strata.Query[*models.Ticket](app.Context()).OrderByDesc(models.TicketColID).First(app.Context())
	if err != nil {
		t.Fatal(err)
	}
	mail.AssertSent(t, mails, func(m appmail.TicketReceived, sent *mail.Mail) bool {
		return m.Number == ticket.ID && m.Subject == "Brake pads worn after a week" && m.Name == "ada.lovelace" &&
			strings.Contains(m.Link, fmt.Sprintf("/tickets/%d/follow?", ticket.ID)) && sent.HasTo("ada.lovelace@example.com")
	})
}

// The mail itself: Porter's look, the number in the subject, and a button
// to the ticket.
func TestTheConfirmationMail(t *testing.T) {
	gtest.NewApp(t, bootstrap.App)

	received := appmail.TicketReceived{Number: 1048, Subject: "Brakes squeak", Name: "Ada", Due: "Tue 22 Dec 09:00", Link: "http://localhost/tickets/1048/follow?signature=abc"}
	mail.Assert(t, received).
		HasSubject("We got your ticket 1048: Brakes squeak").
		SeeInHTML("Thanks, Ada").
		SeeInOrderInHTML([]string{"Ticket 1048:", "Brakes squeak", "Tue 22 Dec 09:00"}).
		SeeInHTML(`href="http://localhost/tickets/1048/follow?signature=abc"`, false).
		SeeInHTML("#0d3b33").          // Porter's pine, on the button
		SeeInHTML(`src="cid:`, false). // the logo travels inside the mail
		SeeInText("Follow your ticket")
}

// A file input left empty sends no file: the ticket goes without one.
func TestATicketWithoutFiles(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeMail(app)
	gtest.FakeStorage(app, "")

	// What a browser sends for an empty file input: a part without a name.
	app.Post("/tickets", newTicket(gtest.FakeFile("", nil))).
		AssertSessionHasNoErrors().AssertRedirect("/tickets/create")
	if n := len(attachments(t, app)); n != 0 {
		t.Errorf("%d attachments, want none", n)
	}
}
