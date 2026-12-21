package feature

import (
	"regexp"
	"testing"

	gtest "github.com/samehelhawary/golara-framework/testing"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"go.opentelemetry.io/otel"

	"helpdesk/app/events"
	"helpdesk/app/listeners"
)

// The load balancer's address (episode 76): every check passes, and it
// still answers while the help desk is down for maintenance.
func TestTheHealthAddress(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase(), gtest.Config("app.maintenance.driver", "array"))

	app.Get("/health").AssertOk().AssertHeader("Cache-Control", "no-store").AssertExactJSON(map[string]any{
		"status":  "ok",
		"checks":  map[string]any{"database": "ok", "cache": "ok", "queue": "ok"},
		"version": "dev",
	})

	app.Command("down").AssertSuccessful()
	page := app.Get("/").AssertServiceUnavailable()
	app.Get("/health").AssertOk()

	// The maintenance page keeps its styles (episode 78): the app serves
	// /build itself, and maintenance mode lets it through.
	css := regexp.MustCompile(`/build/assets/[^"]+\.css`).FindString(page.Content())
	if css == "" {
		t.Fatal("the maintenance page links no stylesheet")
	}
	app.Get(css).AssertOk()
}

// A check that fails makes it 503, and names the check, not the error.
func TestTheHealthAddressNamesWhatFailed(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase(), gtest.Config("cache.default", "missing"))

	app.Get("/health").AssertServiceUnavailable().
		AssertJSONPath("status", "failed").
		AssertJSONPath("checks.cache", "failed").
		AssertJSONPath("checks.database", "ok").
		AssertDontSee("missing")
}

// Our own span: the mail of a new ticket, with its number. The test
// records the spans in memory instead of sending them to Jaeger.
func TestTheMailHasItsOwnSpan(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	gtest.FakeMail(app)
	rec := tracetest.NewSpanRecorder()
	before := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))
	t.Cleanup(func() { otel.SetTracerProvider(before) })

	ticket, _ := bentWheel(t, app)
	if err := (listeners.SendTicketReceived{}).Handle(app.Context(), events.TicketOpened{TicketID: ticket.ID}); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range rec.Ended() {
		names = append(names, s.Name())
		if s.Name() == "mail TicketReceived" {
			for _, a := range s.Attributes() {
				if a.Key == "ticket.id" && a.Value.AsInt64() == ticket.ID {
					return
				}
			}
		}
	}
	t.Errorf("spans %q: want \"mail TicketReceived\" with ticket.id %d", names, ticket.ID)
}
