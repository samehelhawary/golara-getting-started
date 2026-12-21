package feature

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/http/client"
	"github.com/samehelhawary/golara-framework/jsonschema"
	"github.com/samehelhawary/golara-framework/support/chrono"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/webhooks"
	"helpdesk/bootstrap"
)

// withWebhooks sends the test's webhooks to a faked receiver.
var withWebhooks = gtest.Config("services.webhooks.url", "http://shop.test/hooks/porter")

// received decodes the webhooks the fake got, checking each signature as
// a receiver would.
func received(t *testing.T, app *gtest.App, shop *client.Factory) []webhooks.TicketEvent {
	t.Helper()
	var got []webhooks.TicketEvent
	for _, rec := range shop.Recorded(nil) {
		body := []byte(rec.Request.Body())
		if err := webhooks.Verify("test-secret", header(rec.Request, webhooks.SignatureHeader), body, chrono.Now(app.Context())); err != nil {
			t.Fatalf("webhook %s: %v", body, err)
		}
		var w webhooks.TicketEvent
		if err := json.Unmarshal(body, &w); err != nil {
			t.Fatal(err)
		}
		if header(rec.Request, webhooks.DeliveryHeader) != w.ID {
			t.Errorf("delivery header %q, id %q", header(rec.Request, webhooks.DeliveryHeader), w.ID)
		}
		got = append(got, w)
	}
	return got
}

func header(r *client.Request, name string) string {
	if v := r.Header(name); len(v) > 0 {
		return v[0]
	}
	return ""
}

// A new ticket and a solved one reach the receiver, signed.
func TestOtherProgramsHearOfNewAndSolvedTickets(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), withWebhooks)
	app.Seed("StorySeeder")
	shop := gtest.FakeHTTP(app, client.FakeMap{"shop.test/*": client.ResponseOf("", 204)}).PreventStrayRequests()

	newTicketFrom(app, "lena.berg@example.com").AssertSessionHasNoErrors()
	signIn(t, app)
	ticket := ticketURL(t, app, "Gears skip on the hill")
	app.Patch(ticket+"/status", map[string]any{"status": "solved", "agent_id": ""}).AssertRedirect(ticket)
	app.Patch(ticket+"/status", map[string]any{"status": "solved", "agent_id": ""}) // solved already: no second webhook

	got := received(t, app, shop)
	if len(got) != 2 || got[0].Event != "ticket.opened" || got[1].Event != "ticket.solved" {
		t.Fatalf("webhooks: %+v", got)
	}
	if got[1].Ticket.SolvedAt == nil || got[1].Ticket.CustomerEmail != "lena.berg@example.com" || got[0].ID == got[1].ID {
		t.Errorf("solved webhook: %+v", got[1])
	}
}

// What Porter sends matches the schema it publishes.
func TestTheWebhooksMatchTheirSchema(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), withWebhooks)
	app.Seed("StorySeeder")
	shop := gtest.FakeHTTP(app, client.FakeMap{"shop.test/*": client.ResponseOf("", 204)})
	newTicketFrom(app, "lena.berg@example.com")

	app.Get("/webhooks/schema.json").AssertOk().AssertJSONPath("properties.event.enum", []any{"ticket.opened", "ticket.solved"})
	rules := jsonschema.MustRules(jsonschema.MustFromStruct[webhooks.TicketEvent]()).MustCompile()
	sent := shop.Recorded(nil)
	if len(sent) == 0 {
		t.Fatal("no webhook sent")
	}
	for _, rec := range sent {
		var data map[string]any
		if err := json.Unmarshal([]byte(rec.Request.Body()), &data); err != nil {
			t.Fatal(err)
		}
		if err := rules.Validate(app.Context(), data).Err(); err != nil {
			t.Errorf("%s: %v", rec.Request.Body(), err)
		}
	}
}

// A receiver that is down gets the webhook later, with the same id.
func TestAWebhookIsTriedAgain(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), withWebhooks, gtest.Config("queue.default", "database"))
	app.Seed("StorySeeder")
	shop := gtest.FakeHTTP(app, client.FakeMap{"shop.test/*": client.Sequence().PushStatus(500).PushStatus(204)})

	newTicketFrom(app, "lena.berg@example.com")
	work(t, app) // the first try: 500
	app.Travel(11 * time.Second)
	work(t, app) // the second, 10 seconds later: delivered

	got := received(t, app, shop)
	if len(got) != 2 || got[0].ID != got[1].ID {
		t.Fatalf("want the same delivery twice, got %+v", got)
	}
}
