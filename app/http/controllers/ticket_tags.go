package controllers

import (
	"strings"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"

	"helpdesk/app/models"
)

// TicketTags sets the tags of a ticket from a list such as
// "refund, wheels": new words become tags, and words left out are removed.
type TicketTags struct{}

// Handle saves the tags and goes back to the ticket.
func (TicketTags) Handle(c *http.Ctx) error {
	ctx := c
	ticket, _ := routebind.Get[*models.Ticket](c, "ticket") // found by route model binding
	var ids []int64
	for _, name := range strings.Split(c.InputString("tags"), ",") {
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" {
			continue
		}
		tag, err := strata.Query[*models.Tag](ctx).FirstOrCreate(ctx, map[string]any{models.TagColName: name}, nil)
		if err != nil {
			return err
		}
		ids = append(ids, tag.ID)
	}
	if _, err := models.TicketRel.Tags.Sync(ctx, ticket, ids); err != nil {
		return err
	}
	return routing.Redirect(c).Route("tickets.show", ticket.ID).Send()
}
