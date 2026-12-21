package feature

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"testing"

	"github.com/samehelhawary/golara-framework/broadcast"
	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
)

// A new ticket is broadcast on the public desk channel, and says nothing but
// its number: anyone who knows the address may listen.
func TestANewTicketIsBroadcast(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeMail(app)
	// Record broadcasts instead of dropping them (.env.testing sets the
	// "null" connection).
	recorder := broadcast.NewRecorder()
	manager := gtest.Make[*broadcast.Manager](app)
	manager.Set("recorder", recorder)
	manager.SetDefaultDriver("recorder")

	ticket := newcomer(t, app)

	// The payload is the event as JSON, plus "socket", the sender's
	// connection, which is empty here (broadcast.ToOthers fills it).
	got := recorder.Messages()
	want := []broadcast.Message{{
		Channels: []string{"desk"},
		Event:    "ticket.opened",
		Payload:  map[string]any{"ticket_id": json.Number(strconv.FormatInt(ticket.ID, 10)), "socket": nil},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("broadcast %#v, want %#v", got, want)
	}
}

// The page fetches the new ticket's row with the agent's session: only the
// row, and only for the desk.
func TestOneRowOfTheList(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeMail(app)
	ticket := newcomer(t, app)
	row := fmt.Sprintf("/tickets/%d/row", ticket.ID)

	app.Get(row).AssertRedirect("/login")

	signIn(t, app)
	app.Get(row).AssertOk().
		AssertSee("Bent wheel").
		AssertSee(strconv.FormatInt(ticket.ID, 10)).
		AssertSeeHTML(`class="ticket"`).
		AssertDontSee("<html")
}

// recordBroadcasts makes a recorder the broadcast driver: messages are kept
// for the test, and /broadcasting/auth asks the channel rules.
func recordBroadcasts(app *gtest.App) *broadcast.Recorder {
	recorder := broadcast.NewRecorder()
	manager := gtest.Make[*broadcast.Manager](app)
	manager.Set("recorder", recorder)
	manager.SetDefaultDriver("recorder")
	return recorder
}

// A reply goes to the ticket's private channel: its number and the reply's.
func TestAReplyIsBroadcastOnItsTicket(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeMail(app)
	ticket := newcomer(t, app)
	recorder := recordBroadcasts(app)

	signIn(t, app)
	app.Post(fmt.Sprintf("/tickets/%d/replies", ticket.ID), map[string]any{"message": "Can you send a photo?"}).
		AssertSessionHasNoErrors()

	var replies []broadcast.Message
	for _, m := range recorder.Messages() {
		if m.Event == "reply.posted" {
			replies = append(replies, m)
		}
	}
	if len(replies) != 1 || !reflect.DeepEqual(replies[0].Channels, []string{fmt.Sprintf("private-tickets.%d", ticket.ID)}) {
		t.Fatalf("broadcast %#v", replies)
	}
	if replies[0].Payload["ticket_id"] != json.Number(strconv.FormatInt(ticket.ID, 10)) || replies[0].Payload["reply_id"] == nil {
		t.Errorf("payload %#v", replies[0].Payload)
	}
}

// Who may listen to a ticket: the team and the ticket's own customer, as
// for its page. Another customer and a guest may not.
func TestWhoMayListenToATicket(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeMail(app)
	app.Seed("StorySeeder")
	recordBroadcasts(app)
	ticket := newcomer(t, app) // Ada's
	join := map[string]any{"channel_name": fmt.Sprintf("private-tickets.%d", ticket.ID), "socket_id": "1234.5678"}

	app.Post("/broadcasting/auth", join).AssertForbidden()

	app.ActingAs(customerAccount(t, app, "ada.lovelace@example.com")).Post("/broadcasting/auth", join).AssertOk()

	app.ActingAs(customerAccount(t, app, "someone.else@example.com")).Post("/broadcasting/auth", join).AssertForbidden()

	signIn(t, app)
	app.Post("/broadcasting/auth", join).AssertOk()
}

// A page catches up with the messages after the last one it has: only
// those, without the rest of the page.
func TestTheMessagesAfterOne(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeMail(app)
	ticket := newcomer(t, app) // its first message: "Help"
	page := fmt.Sprintf("/tickets/%d", ticket.ID)
	signIn(t, app)
	app.Post(page+"/replies", map[string]any{"message": "Can you send a photo?"}).AssertSessionHasNoErrors()

	first, _, err := strata.Query[*models.Reply](app.Context()).Where(models.ReplyColTicketID, ticket.ID).OrderBy(models.ReplyColID).First(app.Context())
	if err != nil {
		t.Fatal(err)
	}
	app.Get(fmt.Sprintf("%s?part=messages&after=%d", page, first.ID)).AssertOk().
		AssertSee("Can you send a photo?").
		AssertDontSee("<html", "Answer the customer").
		AssertDontSeeHTML(fmt.Sprintf(`data-reply="%d"`, first.ID))
	app.Get(page + "?part=messages&after=0").AssertOk().AssertSeeHTML(fmt.Sprintf(`data-reply="%d"`, first.ID))
}

// Who has a ticket open is for the team only, and each agent is seen with
// their name and face.
func TestOnlyTheTeamSeesWhoIsLooking(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeMail(app)
	app.Seed("StorySeeder")
	recordBroadcasts(app)
	ticket := newcomer(t, app) // Ada's
	join := map[string]any{"channel_name": fmt.Sprintf("presence-looking.%d", ticket.ID), "socket_id": "1234.5678"}

	app.Post("/broadcasting/auth", join).AssertForbidden()
	app.ActingAs(customerAccount(t, app, "ada.lovelace@example.com")).Post("/broadcasting/auth", join).AssertForbidden()

	agent := signIn(t, app)
	// The recorder answers with what the channel rule returned: what the
	// others on the channel see of this agent.
	var answer struct {
		Result struct {
			Name, Initials string
		} `json:"result"`
	}
	app.Post("/broadcasting/auth", join).AssertOk().DecodeJSON(&answer)
	if member := answer.Result; member.Name != agent.Name || member.Initials == "" {
		t.Errorf("the others see %+v of %s", member, agent.Name)
	}
}
