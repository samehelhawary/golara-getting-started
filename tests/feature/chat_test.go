package feature

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/http/client"
	"github.com/samehelhawary/golara-framework/notify"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/app/notifications"
	"helpdesk/app/notifications/chat"
	"helpdesk/bootstrap"
)

// withRoom gives the test a team room: .env.testing has none, so other
// tests send nothing to a chat tool.
var withRoom = gtest.Config("services.chat.webhook", "http://chat.test/hooks/desk")

// urgent is the form of an urgent ticket.
func urgent() map[string]any {
	t := newTicket()
	t["subject"], t["priority"] = "Rear brake failed", "urgent"
	return t
}

// An urgent ticket is posted in the team's room. The chat tool is busy once; the channel tries again a
// second later.
func TestUrgentTicketsGoToTheRoom(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), withRoom)
	gtest.FakeMail(app)
	sleeps := gtest.FakeSleep(app)
	room := gtest.FakeHTTP(app, client.FakeMap{
		"chat.test/hooks/*": client.Sequence().PushStatus(503).Push("ok"),
	}).PreventStrayRequests()

	app.Post("/tickets", urgent()).AssertSessionHasNoErrors()

	room.AssertSentCount(t, 2) // the 503, then the retry
	room.AssertSent(t, func(r *client.Request, _ *client.Response) bool {
		return r.Method() == "POST" && r.URL() == "http://chat.test/hooks/desk" && r.IsJSON() &&
			r.Get("color") == "danger" && r.Get("text") != nil
	})
	sleeps.AssertSequence(t, time.Second)
}

// Other tickets stay out of the room.
func TestOnlyUrgentTicketsGoToTheRoom(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), withRoom)
	gtest.FakeMail(app)
	sent := gtest.FakeNotifications(app)

	app.Post("/tickets", newTicket()).AssertSessionHasNoErrors()
	notify.AssertNothingSent(t, sent)

	app.Post("/tickets", urgent()).AssertSessionHasNoErrors()
	notify.AssertSentOnDemand(t, sent, func(n notify.Notification, to *notify.AnonymousNotifiable) bool {
		u, ok := n.(notifications.UrgentTicket)
		return ok && u.Subject == "Rear brake failed" && to.Routes()[chat.Name] == "http://chat.test/hooks/desk"
	})
}

// An agent sets their own room; then the news about their tickets goes
// there too. Customers have no room.
func TestAnAgentsOwnRoom(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	sent := gtest.FakeNotifications(app)
	app.Seed("StorySeeder")
	ada := customerAccount(t, app, "ada.lovelace@example.com")
	ticket, agent := bentWheel(t, app)

	app.ActingAs(agent).Put("/profile/chat", map[string]any{"chat_webhook_url": "not an address"}).
		AssertSessionHasErrors(map[string]any{"chat_webhook_url": "Paste the whole address, starting with https://"})
	app.Put("/profile/chat", map[string]any{"chat_webhook_url": "https://chat.example.com/hooks/grace"}).
		AssertSessionHasNoErrors().AssertRedirect("/profile")
	app.ActingAs(ada).Put("/profile/chat", map[string]any{"chat_webhook_url": "https://chat.example.com/hooks/ada"}).AssertForbidden()

	url := fmt.Sprintf("/tickets/%d", ticket.ID)
	app.Post(url+"/replies", map[string]any{"message": "The courier comes on Monday."}).AssertSessionHasNoErrors()
	notify.AssertSentTo(t, sent, agent, func(n notifications.CustomerReplied, channels []string) bool {
		return slices.Contains(channels, chat.Name)
	})

	// Empty stops the messages.
	app.ActingAs(agent).Put("/profile/chat", map[string]any{"chat_webhook_url": ""}).AssertSessionHasNoErrors()
	again, _, err := strata.Query[*models.User](app.Context()).Find(app.Context(), agent.ID)
	if err != nil || again.ChatWebhookURL != nil {
		t.Errorf("chat room = %v, %v", again.ChatWebhookURL, err)
	}
}
