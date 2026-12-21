package feature

import (
	"strconv"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/mail"
	"github.com/samehelhawary/golara-framework/notify"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	appmail "helpdesk/app/mail"
	"helpdesk/app/models"
	"helpdesk/app/notifications"
	"helpdesk/bootstrap"
)

// The tasks are in the schedule: the warnings every minute, the morning
// mail at half past seven on weekdays, and old tickets closed at six.
func TestTheSchedule(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App)
	app.Command("schedule:list").
		ExpectsOutputToContain("*  * * * *   deadline-warnings").
		ExpectsOutputToContain("30 7 * * 1-5 morning-digest").
		ExpectsOutputToContain("0  6 * * *   tickets:close-stale --force").
		AssertExitCode(0)
}

// An agent hears about a ticket half an hour before its deadline, and
// again when it turns late: each warning once. A new deadline earns new
// warnings.
func TestAgentsHearAboutDeadlines(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	sent := gtest.FakeNotifications(app)
	app.Seed("StorySeeder")
	ctx := app.Context()
	now := app.FreezeTime()
	ticket, agent := bentWheel(t, app)
	ticket.DueAt = now.Add(time.Hour)
	if err := strata.Save(ctx, ticket); err != nil {
		t.Fatal(err)
	}
	warn := func() {
		t.Helper()
		if _, err := desk.WarnDeadlines(ctx); err != nil {
			t.Fatal(err)
		}
	}

	warn() // an hour to go: nothing yet
	notify.AssertNotSentTo[notifications.DeadlineWarning](t, sent, agent)

	app.Travel(35 * time.Minute) // 25 minutes to go
	warn()
	warn()
	notify.AssertSentToTimes[notifications.DeadlineWarning](t, sent, agent, 1)
	notify.AssertSentTo(t, sent, agent, func(n notifications.DeadlineWarning, _ []string) bool {
		return n.Ticket == ticket.ID && !n.Late && n.Due == ticket.DueAt.In(strata.Location()).Format("15:04")
	})

	app.Travel(30 * time.Minute) // 5 minutes late
	warn()
	warn()
	notify.AssertSentToTimes[notifications.DeadlineWarning](t, sent, agent, 2)
	notify.AssertSentTo(t, sent, agent, func(n notifications.DeadlineWarning, _ []string) bool { return n.Late })

	// Made urgent with a new deadline in 20 minutes: warned again.
	ticket, _, err := strata.Find[*models.Ticket](ctx, ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
	ticket.DueAt = now.Add(85 * time.Minute) // 20 minutes from the clock's time
	if err := strata.Save(ctx, ticket); err != nil {
		t.Fatal(err)
	}
	warn()
	notify.AssertSentToTimes[notifications.DeadlineWarning](t, sent, agent, 3)
}

// The morning mail lists an agent's tickets due today, late ones marked.
func TestTheMorningDigest(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	mails := gtest.FakeMail(app)
	app.Seed("StorySeeder")
	now := app.FreezeTime()
	ticket, agent := bentWheel(t, app)
	ticket.DueAt = now.Add(-time.Minute) // a minute late
	if err := strata.Save(app.Context(), ticket); err != nil {
		t.Fatal(err)
	}

	app.Command("schedule:test", "--name=morning-digest").AssertExitCode(0)

	mail.AssertQueued(t, mails, func(m appmail.DailyDigest, sent *mail.Mail) bool {
		return sent.HasTo(agent.Email) && len(m.Due) == 1 && m.Late == 1 &&
			m.Due[0]["number"] == strconv.FormatInt(ticket.ID, 10) && m.Due[0]["late"] == "yes"
	})
	mail.Assert(t, appmail.DailyDigest{Name: "Grace", Day: "Monday 21 December", Late: 1,
		Due: []map[string]string{{"number": "1003", "subject": "Front wheel arrived bent", "time": "09:00", "late": "yes"}}, More: 4}).
		HasSubject("Good morning: 5 tickets due today, 1 late").
		SeeInOrderInText([]string{"09:00", "ticket 1003: Front wheel arrived bent (late)", "And 4 more on the desk.", "Late: 1"})
}
