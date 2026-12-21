package desk

import (
	"context"
	"errors"
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/katana/dynamic"
	"github.com/samehelhawary/golara-framework/log"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/models"
	"helpdesk/app/tenant"
)

// A saved reply is a template its author runs on our server (episode 70):
// it gets the data below and Katana's own functions, nothing else, and
// small limits. No reply is longer than a few lines.
var replyLimits = []dynamic.Option{
	dynamic.WithMaxSize(4000),      // the source, as the form allows
	dynamic.WithMaxOutput(8000),    // the reply it writes
	dynamic.WithMaxIterations(200), // all its loops together
	// No loader and no templates: @include finds nothing to include.
}

// replyTimeout is how long one render may take.
const replyTimeout = 100 * time.Millisecond

// ParseReply checks a saved reply's body: nil, or what is wrong and where.
func ParseReply(name, body string) (*dynamic.Template, error) {
	return dynamic.Parse(body, append([]dynamic.Option{dynamic.WithName(name)}, replyLimits...)...)
}

// ReplyData is what a saved reply may use, for a ticket and the agent
// answering it: plain values, no models.
func ReplyData(ctx context.Context, t *models.Ticket, agent *models.User) map[string]any {
	customer := ""
	if t.Customer != nil {
		customer = t.Customer.Name
	}
	agentName := ""
	if agent != nil {
		agentName = agent.Name
	}
	return map[string]any{
		"customer": map[string]any{"name": customer, "first_name": firstName(customer)},
		"ticket": map[string]any{
			"number":  t.ID,
			"subject": t.Subject,
			"due":     DueText(t),
			"late":    t.SolvedAt == nil && t.DueAt.Before(chrono.Now(ctx)),
		},
		"agent": map[string]any{"name": agentName, "first_name": firstName(agentName)},
		"shop":  tenant.Name(ctx),
	}
}

// SampleReplyData is the data of a made-up ticket, to check and preview a
// saved reply before any agent uses it.
func SampleReplyData(ctx context.Context) map[string]any {
	now := chrono.Now(ctx)
	sample := &models.Ticket{Subject: "Front wheel arrived bent", DueAt: now.Add(3 * time.Hour),
		Customer: &models.Customer{Name: "Ada Lovelace"}}
	sample.ID = 1048
	return ReplyData(ctx, sample, &models.User{Name: "Grace Hopper"})
}

// RenderReply renders a saved reply for a ticket, within replyTimeout.
func RenderReply(ctx context.Context, r *models.SavedReply, data map[string]any) (string, error) {
	tpl, err := ParseReply(r.Name, r.Body)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, replyTimeout)
	defer cancel()
	out, err := tpl.ExecuteString(ctx, data)
	if err != nil {
		return "", err
	}
	// Katana escapes for HTML: O'Brien comes out as O&#039;Brien. A reply
	// is plain text, which the pages escape when they show it, so it goes
	// back to plain text here.
	return html.UnescapeString(out), nil
}

// ReplyError says what is wrong with a template, for the person who wrote
// it: "Line 2, column 17: unexpected end of expression".
func ReplyError(err error) string {
	var e *dynamic.Error
	if errors.As(err, &e) {
		return fmt.Sprintf("Line %d, column %d: %s", e.Line, e.Col, e.Msg)
	}
	return err.Error()
}

// firstName is the first word of a name.
func firstName(name string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(name), " ")
	return first
}

// ReadyReply is a saved reply rendered for one ticket: its text, or what
// is wrong with it.
type ReadyReply struct {
	Name  string
	Text  string
	Error string
}

// ReadyReplies renders the shop's saved replies for a ticket and the agent
// answering it. A reply with a mistake comes back with its message, and
// the page shows it instead of failing.
func ReadyReplies(ctx context.Context, t *models.Ticket, agent *models.User) ([]ReadyReply, error) {
	replies, err := strata.Query[*models.SavedReply](ctx).OrderBy(models.SavedReplyColName).Get(ctx)
	if err != nil {
		return nil, err
	}
	data := ReplyData(ctx, t, agent)
	out := make([]ReadyReply, 0, len(replies))
	for _, r := range replies {
		text, err := RenderReply(ctx, r, data)
		if err != nil {
			log.Warn(ctx, "saved reply failed", "reply", r.ID, "error", err)
			out = append(out, ReadyReply{Name: r.Name, Error: ReplyError(err)})
			continue
		}
		out = append(out, ReadyReply{Name: r.Name, Text: text})
	}
	return out, nil
}
