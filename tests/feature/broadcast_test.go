package feature

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"testing"

	"github.com/samehelhawary/golara-framework/broadcast"
	gtest "github.com/samehelhawary/golara-framework/testing"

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
