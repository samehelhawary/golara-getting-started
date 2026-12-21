package seeders

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/database/seed"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/factory"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/enums"
	"helpdesk/app/models"
	"helpdesk/database/factories"
)

func init() { seed.Register("StaleSeeder", StaleSeeder{}) }

// StaleSeeder adds 120 tickets from a month ago that still wait for their
// customer: the team answered last, and nobody wrote back. Episode 49's
// tickets:close-stale closes them. Run it on its own:
// golara dock app db:seed --class=StaleSeeder
type StaleSeeder struct{}

// Run seeds the old tickets, on a clock set a month back.
func (StaleSeeder) Run(ctx context.Context) error {
	ctx = strata.WithoutEvents(ctx)
	ctx = chrono.WithClock(ctx, chrono.NewFake(chrono.Now(ctx).AddDate(0, 0, -30)))
	customers, err := strata.Query[*models.Customer](ctx).Get(ctx)
	if err != nil {
		return err
	}
	agents, err := strata.Query[*models.User](ctx).Where(models.UserColRole, enums.RoleAgent).Get(ctx)
	if err != nil {
		return err
	}
	if len(customers) == 0 || len(agents) == 0 {
		return nil // seed the database first
	}
	_, err = factories.TicketFactory.
		State(func(f *factory.F, t *models.Ticket) {
			t.CustomerID = customers[f.IntN(len(customers))].ID
			t.AgentID = &agents[f.IntN(len(agents))].ID
			t.Status = enums.StatusWaiting
			t.DueAt = t.CreatedAt.Add(time.Duration(f.IntRange(2, 30)) * time.Hour)
			late := models.DeadlineLate
			t.DeadlineNotice = &late // warned back then
		}).
		// Customer, then the team: the customer's turn.
		Has(factory.Children(models.TicketRel.Replies, factories.ReplyFactory.Count(2))).
		Count(120).
		Create(ctx)
	return err
}
