package feature

import (
	"context"
	"errors"
	"testing"

	"github.com/samehelhawary/golara-framework/database"
	gevents "github.com/samehelhawary/golara-framework/events"
	"github.com/samehelhawary/golara-framework/support/chrono"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	"helpdesk/app/enums"
	"helpdesk/app/events"
	"helpdesk/bootstrap"
)

// A new ticket tells the app, and three listeners hear it.
func TestANewTicketTellsTheApp(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeMail(app)
	fake := gtest.FakeEvents(app, gevents.FakeOnly(gevents.Type[events.TicketOpened]()))

	app.Post("/tickets", newTicket()).AssertSessionHasNoErrors()

	gevents.AssertDispatchedOnce[events.TicketOpened](t, fake)
	gevents.AssertDispatched(t, fake, func(e events.TicketOpened) bool { return e.TicketID > 0 })
	for _, l := range []string{"listeners.SendTicketReceived", "listeners.TellTheRoom", "listeners.CountTicket"} {
		gevents.AssertListening[events.TicketOpened](t, fake, l)
	}
}

// The listeners hear a ticket only once it is saved: a ticket whose
// transaction is rolled back is never counted, mailed or posted.
func TestNoEventForATicketThatWasNeverSaved(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	mails := gtest.FakeMail(app)
	ctx := app.Context()
	conn, err := database.ManagerFrom(ctx).Connection()
	if err != nil {
		t.Fatal(err)
	}

	oops := errors.New("something after the ticket failed")
	err = conn.Transaction(ctx, func(ctx context.Context) error {
		if _, err := desk.OpenTicket(ctx, desk.NewTicket{Email: "ada.lovelace@example.com", Subject: "Bent wheel", Message: "Help", Priority: enums.PriorityUrgent}); err != nil {
			return err
		}
		return oops
	})
	if !errors.Is(err, oops) {
		t.Fatalf("err = %v", err)
	}
	mails.AssertNothingSent(t)
	today, err := desk.OpenedOn(ctx, chrono.Now(ctx).Format("2006-01-02"))
	if err != nil || today.Total != 0 {
		t.Errorf("counted %+v (%v)", today, err)
	}
}

// Admins see today's new tickets on the Team page.
func TestTheTeamPageCountsNewTickets(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), withRoom)
	gtest.FakeMail(app)
	gtest.FakeNotifications(app)

	app.Post("/tickets", newTicket()).AssertSessionHasNoErrors()
	app.Post("/tickets", urgent()).AssertSessionHasNoErrors()

	signInAdmin(t, app)
	app.Get("/dashboard").AssertOk().AssertSeeInOrder("New today", "2", "Urgent", "1")
}
