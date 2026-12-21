package resources

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/http/resource"
	"github.com/samehelhawary/golara-framework/routing"

	"helpdesk/app/models"
)

// TicketResource is a ticket as the API shows it to its customer: what
// they see on the site, and nothing of the team's (notes, deadlines,
// tags, refunds, history, who works on it). A field that isn't written
// here isn't sent.
var TicketResource = resource.Of(func(c *http.Ctx, t *models.Ticket) resource.Map {
	return resource.Map{
		{"id", t.ID},
		{"subject", t.Subject},
		{"status", t.Status},              // "new", "open", "waiting", "solved"
		{"status_text", t.Status.Label()}, // what the site says
		{"opened_at", t.CreatedAt},
		{"updated_at", t.UpdatedAt},
		{"solved_at", resource.When(t.SolvedAt != nil, t.SolvedAt)},
		// Only what the handler loaded: the list counts the replies, the
		// ticket itself brings them.
		{"replies_count", resource.WhenCounted(t, "replies", nil)},
		{"replies", resource.WhenLoaded(t, "replies", func() any { return ReplyResource.Collection(t.Replies) })},
		{"links", resource.Map{{"self", link(c, "api.tickets.show", t.ID)}, {"web", link(c, "tickets.show", t.ID)}}},
	}
})

func link(c *http.Ctx, route string, params ...any) string {
	u, _ := routing.URLFor(c).Route(route, params...)
	return u
}
