package unit

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"helpdesk/app/webhooks"
)

// A receiver checks the signature of the bytes it got, as they came.
func TestAWebhookSignature(t *testing.T) {
	now := time.Date(2026, 12, 21, 11, 52, 26, 0, time.UTC)
	body, _ := json.Marshal(webhooks.TicketEvent{ID: "97a51719", Event: "ticket.opened", Ticket: webhooks.Ticket{ID: 1466, Subject: "Brakes & gears squeak"}})
	sig := webhooks.Sign("secret", now, body)

	if err := webhooks.Verify("secret", sig, body, now.Add(time.Minute)); err != nil {
		t.Fatalf("the bytes as sent: %v", err)
	}
	if err := webhooks.Verify("other", sig, body, now); err == nil {
		t.Error("another secret passed")
	}
	if err := webhooks.Verify("secret", sig, []byte(strings.Replace(string(body), "1466", "1467", 1)), now); err == nil {
		t.Error("a changed body passed")
	}
	if err := webhooks.Verify("secret", sig, body, now.Add(6*time.Minute)); err == nil {
		t.Error("a six-minute-old signature passed")
	}
	// The mistake of episode 62: Go writes "&" as \u0026; a receiver that
	// decodes the JSON and encodes it again checks other bytes.
	again := strings.ReplaceAll(string(body), `\u0026`, "&")
	if err := webhooks.Verify("secret", sig, []byte(again), now); err == nil {
		t.Error("the JSON encoded again passed")
	}
}
