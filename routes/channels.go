package routes

import (
	"context"
	"strconv"

	"github.com/samehelhawary/golara-framework/auth/gate"
	"github.com/samehelhawary/golara-framework/broadcast"
	"github.com/samehelhawary/golara-framework/database/strata"

	"helpdesk/app/models"
	"helpdesk/resources/views"
)

// Channels says who may listen to each private channel (episode 55), as
// the source framework's routes/channels.php. The browser asks
// /broadcasting/auth before it joins one.
func Channels(m *broadcast.Manager) {
	// One ticket's conversation: whoever may view the ticket, by the same
	// policy as its page: the team, and the customer it belongs to.
	m.Channel("tickets.{ticket}", broadcast.For(func(ctx context.Context, user *models.User, p broadcast.Params) (any, error) {
		id, err := strconv.ParseInt(p.String("ticket"), 10, 64)
		if user == nil || err != nil {
			return false, nil
		}
		ticket, found, err := strata.Find[*models.Ticket](ctx, id)
		if err != nil || !found {
			return false, err
		}
		return gate.Allows(ctx, "view", ticket), nil
	}))

	// Who has a ticket open (episode 56): a presence channel, for the team
	// only. The answer is what the others see of this agent.
	m.Channel("looking.{ticket}", broadcast.For(func(ctx context.Context, user *models.User, p broadcast.Params) (any, error) {
		if user == nil || !user.IsStaff() {
			return false, nil
		}
		return views.Member(user), nil
	}))
}
