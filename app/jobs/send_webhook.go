package jobs

import (
	"context"
	"encoding/json"
	"time"

	"github.com/samehelhawary/golara-framework/http/client"
	"github.com/samehelhawary/golara-framework/queue"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/desk"
	"helpdesk/app/webhooks"
)

func init() { queue.Register[SendWebhook]("jobs.SendWebhook") }

// SendWebhook delivers one webhook (episode 62). It keeps the payload as it
// was when the event happened, and signs it when it is sent: a retry an
// hour later carries a fresh signature, and the same delivery id.
type SendWebhook struct {
	Webhook webhooks.TicketEvent `json:"webhook"`
}

// Options: a receiver that is down gets the webhook later: in 10 seconds,
// a minute, 10 minutes, then an hour.
func (SendWebhook) Options() queue.Options {
	return queue.Options{Tries: 5, Backoff: []time.Duration{10 * time.Second, time.Minute, 10 * time.Minute, time.Hour}}
}

// Handle signs and posts the webhook. Any answer but a 2xx is a failure,
// and the job tries again.
func (j SendWebhook) Handle(ctx context.Context) error {
	url, secret := desk.WebhookTarget(ctx)
	if url == "" {
		return nil
	}
	body, err := json.Marshal(j.Webhook)
	if err != nil {
		return err
	}
	resp, err := client.New().
		Timeout(5*time.Second).
		WithUserAgent("Porter-Webhooks/1.0").
		WithHeader(webhooks.SignatureHeader, webhooks.Sign(secret, chrono.Now(ctx), body)).
		WithHeader(webhooks.DeliveryHeader, j.Webhook.ID).
		WithBody(body).
		Post(ctx, url, nil)
	if err != nil {
		return err
	}
	defer resp.Close()
	return resp.Throw()
}
