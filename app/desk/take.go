package desk

import (
	"context"
	"strconv"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	gevents "github.com/samehelhawary/golara-framework/events"
	"github.com/samehelhawary/golara-framework/foundation"

	"helpdesk/app/events"
	"helpdesk/app/models"
)

// Take gives the ticket to the agent when nobody has it yet. won is false
// when someone else has it; holder is then their name.
//
// Twenty agents can click at the same moment: each one waits for the
// ticket's lock (in Redis, shared by every server), and looks at the
// ticket only while holding it. So the first one takes it, and the others
// see who did.
func Take(ctx context.Context, ticketID int64, agent *models.User) (won bool, holder string, err error) {
	lock, err := foundation.FromContext(ctx).Cache().Lock("tickets:take:"+strconv.FormatInt(ticketID, 10), 10*time.Second)
	if err != nil {
		return false, "", err
	}
	// Wait up to 3 seconds, trying every 20 ms.
	if err := lock.BetweenBlockedAttemptsSleepFor(20*time.Millisecond).Block(ctx, 3*time.Second); err != nil {
		return false, "", err
	}
	defer lock.Release(context.WithoutCancel(ctx)) //nolint:errcheck // it expires after 10 seconds anyway

	ticket, found, err := strata.Query[*models.Ticket](ctx).With(models.TicketRel.Agent).Where(models.TicketColID, ticketID).First(ctx)
	if err != nil || !found {
		return false, "", err
	}
	if ticket.AgentID != nil {
		return false, ticket.Agent.Name, nil
	}
	ticket.AgentID = &agent.ID
	if err := strata.Save(ctx, ticket); err != nil {
		return false, "", err
	}
	// Only the winner gets here, so the take is announced once.
	if err := gevents.Dispatch(ctx, events.TicketTaken{TicketID: ticket.ID, AgentID: agent.ID, Agent: agent.Name}); err != nil {
		return false, "", err
	}
	return true, agent.Name, nil
}
