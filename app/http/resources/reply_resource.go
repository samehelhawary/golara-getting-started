package resources

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/http/resource"

	"helpdesk/app/models"
)

// ReplyResource is one message of a ticket's conversation: the customer's
// own, or the team's, with the agent's name.
var ReplyResource = resource.Of(func(c *http.Ctx, r *models.Reply) resource.Map {
	from, author := "customer", ""
	if r.ByTeam() {
		from = "team"
		if r.User != nil {
			author = r.User.Name
		}
	}
	return resource.Map{
		{"id", r.ID},
		{"from", from},
		{"author", resource.When(author != "", author)},
		{"message", r.Body},
		{"sent_at", r.CreatedAt},
	}
})
