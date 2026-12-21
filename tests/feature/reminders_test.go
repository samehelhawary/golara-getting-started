package feature

import (
	"fmt"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/bus"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/http/client"
	"github.com/samehelhawary/golara-framework/mail"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/enums"
	"helpdesk/app/jobs"
	appmail "helpdesk/app/mail"
	"helpdesk/app/models"
)

// Next week's reminder, tested today (episode 74). The clock is frozen
// and moved by days; the fakes catch what would leave the app: the mail,
// and the webhook when the ticket closes.
func TestNextWeeksReminder(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase(), withWebhooks)
	app.Seed("StorySeeder")
	mails := gtest.FakeMail(app)
	shop := gtest.FakeHTTP(app, client.FakeMap{"shop.test/*": client.ResponseOf("", 204)}).PreventStrayRequests()
	delivery := app.FreezeUUIDs()
	answered := app.FreezeTime()

	// Grace answers Ada and waits for her.
	ticket, grace := bentWheel(t, app)
	page := fmt.Sprintf("/tickets/%d", ticket.ID)
	app.ActingAs(grace).Post(page+"/replies", map[string]any{"message": "Could you send a photo of the wheel?"}).AssertSessionHasNoErrors()
	app.Patch(page+"/status", map[string]any{"status": "waiting", "agent_id": grace.ID}).AssertSessionHasNoErrors()

	// Six days later: nothing yet.
	app.Travel(6 * 24 * time.Hour)
	app.Command("tickets:remind").ExpectsOutputToContain("0 reminders").AssertExitCode(0)
	mail.AssertNotSent[appmail.WaitingReminder](t, mails)

	// A week later: the reminder, with the day it closes. (The other is
	// Jocelyn Bell's "Is the red frame coming back?", also waiting.)
	app.Travel(24*time.Hour + time.Minute)
	app.Command("tickets:remind").ExpectsOutputToContain("2 reminders").AssertExitCode(0)
	closes := answered.Add(14 * 24 * time.Hour).Format("Monday 2 January")
	mail.AssertSent(t, mails, func(m appmail.WaitingReminder, sent *mail.Mail) bool {
		return m.Number == ticket.ID && m.Name == "Ada Lovelace" && m.Closes == closes && sent.HasTo("ada.lovelace@example.com")
	})
	app.Get(page).AssertSee("reminded the customer: without an answer, the ticket closes on " + closes)

	// Once a week, not every morning.
	app.Travel(24 * time.Hour)
	app.Command("tickets:remind").ExpectsOutputToContain("0 reminders").AssertExitCode(0)

	// Two weeks without an answer: the ticket closes, and the shop hears of it.
	app.Travel(6 * 24 * time.Hour)
	app.Command("tickets:close-stale", "--force").AssertExitCode(0)
	app.AssertDatabaseHas("tickets", map[string]any{"id": ticket.ID, "status": enums.StatusSolved})
	hooks := received(t, app, shop)
	if n := len(hooks); n == 0 || hooks[n-1].Event != "ticket.solved" || hooks[n-1].ID != delivery.String() {
		t.Errorf("webhooks: %+v; want ticket.solved with the delivery id %s", hooks, delivery)
	}
}

// An answer from the customer starts the week again.
func TestAnAnswerPutsTheReminderOff(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	mails := gtest.FakeMail(app)
	app.FreezeTime()
	ticket, _ := bentWheel(t, app)
	ticket.Status = enums.StatusWaiting
	if err := strata.Save(app.Context(), ticket); err != nil {
		t.Fatal(err)
	}

	app.Travel(5 * 24 * time.Hour)
	if err := strata.Save(app.Context(), &models.Reply{TicketID: ticket.ID, Body: "Here is the photo."}); err != nil {
		t.Fatal(err)
	}
	app.Travel(5 * 24 * time.Hour) // ten days after the ticket, five after the answer
	app.Command("tickets:remind").AssertExitCode(0)
	mail.AssertNotSent(t, mails, func(m appmail.WaitingReminder, _ *mail.Mail) bool { return m.Number == ticket.ID })
}

// The command only queues the jobs; the bus fake keeps them.
func TestRemindersAreQueued(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	jobsBus := gtest.FakeBus(app)
	app.FreezeTime()
	ticket, _ := bentWheel(t, app)
	ticket.Status = enums.StatusWaiting
	if err := strata.Save(app.Context(), ticket); err != nil {
		t.Fatal(err)
	}
	app.Travel(8 * 24 * time.Hour)

	app.Command("tickets:remind").AssertExitCode(0)
	bus.AssertDispatched(t, jobsBus, func(j jobs.RemindCustomer) bool { return j.TicketID == ticket.ID })
	bus.AssertDispatchedTimes(t, jobsBus, 1, func(j jobs.RemindCustomer) bool { return j.TicketID == ticket.ID })
}
