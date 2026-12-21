package feature

import (
	"strconv"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	"helpdesk/bootstrap"
)

// The Team page asks four questions at once: the team, today's new
// tickets, the desk's open and late tickets, and each agent's load.
func TestTheTeamPageNumbers(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	now := app.FreezeTime()
	ticket, agent := bentWheel(t, app)
	ticket.DueAt = now.Add(-time.Hour)
	if err := strata.Save(app.Context(), ticket); err != nil {
		t.Fatal(err)
	}
	numbers, err := desk.CountNumbers(app.Context(), now)
	if err != nil {
		t.Fatal(err)
	}

	signInAdmin(t, app)
	app.Get("/dashboard").AssertOk().
		AssertSeeInOrder("New today", "Urgent today", "Open", itoa(numbers.Open), "Late", itoa(numbers.Late)).
		AssertSeeInOrder(agent.Name, "1 open", "1 late")
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
