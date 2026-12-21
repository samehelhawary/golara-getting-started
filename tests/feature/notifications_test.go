package feature

import (
	"fmt"
	"slices"
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/notify"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/app/notifications"
	"helpdesk/bootstrap"
	"helpdesk/database/factories"
)

// bentWheel is the seeded ticket of Ada, given to a new agent.
func bentWheel(t *testing.T, app *gtest.App) (*models.Ticket, *models.User) {
	t.Helper()
	agent, err := factories.UserFactory.CreateOne(app.Context(), "agent")
	if err != nil {
		t.Fatal(err)
	}
	ticket, found, err := strata.Query[*models.Ticket](app.Context()).Where(models.TicketColSubject, "Front wheel arrived bent").First(app.Context())
	if err != nil || !found {
		t.Fatalf("no ticket: %v", err)
	}
	ticket.AgentID = &agent.ID
	if err := strata.Save(app.Context(), ticket); err != nil {
		t.Fatal(err)
	}
	return ticket, agent
}

// The customer answers: the ticket's agent is told, in the bell and by
// mail. The agent's own reply tells nobody.
func TestTheAgentHearsTheCustomer(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	sent := gtest.FakeNotifications(app)
	app.Seed("StorySeeder")
	ada := customerAccount(t, app, "ada.lovelace@example.com")
	ticket, agent := bentWheel(t, app)
	url := fmt.Sprintf("/tickets/%d", ticket.ID)

	app.ActingAs(ada).Post(url+"/replies", map[string]any{"message": "The new wheel runs true. Thank you!"}).
		AssertSessionHasNoErrors().AssertRedirect(url)

	notify.AssertSentTo(t, sent, agent, func(n notifications.CustomerReplied, channels []string) bool {
		return n.Ticket == ticket.ID && n.Excerpt == "The new wheel runs true. Thank you!" &&
			n.Link == "http://localhost"+url && slices.Equal(channels, []string{notify.Database, notify.Mail})
	})

	app.ActingAs(agent).Post(url+"/replies", map[string]any{"message": "Glad to hear it."}).AssertSessionHasNoErrors()
	notify.AssertCount(t, sent, 1)
}

// The bell shows 1; opening the news goes to the ticket, and the bell is
// quiet again.
func TestTheBell(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeMail(app)
	app.Seed("StorySeeder")
	ada := customerAccount(t, app, "ada.lovelace@example.com")
	ticket, agent := bentWheel(t, app)
	url := fmt.Sprintf("/tickets/%d", ticket.ID)

	app.ActingAs(ada).Post(url+"/replies", map[string]any{"message": "The new wheel runs true."}).AssertSessionHasNoErrors()

	app.ActingAs(agent).Get("/tickets").AssertSeeText("1 unread")
	news, found, err := notify.NotificationsOf(app.Context(), notify.ModelRoute(agent)).First(app.Context())
	if err != nil || !found {
		t.Fatalf("no news: %v", err)
	}
	app.Get("/notifications").AssertOk().AssertSee("answered ticket", "The new wheel runs true.")
	app.Get("/notifications/" + news.ID).AssertRedirect(url)
	app.Get("/tickets").AssertDontSee("unread")

	// Someone else's news is not found.
	other, err := factories.UserFactory.CreateOne(app.Context(), "agent")
	if err != nil {
		t.Fatal(err)
	}
	app.ActingAs(other).Get("/notifications/" + news.ID).AssertNotFound()
}
