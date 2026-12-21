package seeders

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/seed"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/factory"

	"helpdesk/app/models"
	"helpdesk/app/tenant"
	"helpdesk/database/factories"
)

func init() { seed.Register("HarbourSeeder", HarbourSeeder{}) }

// Harbour is the second shop's id: Harbour Cycles, at harbour.localhost.
const Harbour int64 = 2

// HarbourSeeder gives the second shop (episode 69) its own team and its
// own tickets: an admin, an agent, 30 customers and 40 tickets.
type HarbourSeeder struct{}

// Run seeds Harbour Cycles. Everything made with this context belongs to it.
func (HarbourSeeder) Run(ctx context.Context) error {
	ctx = strata.WithoutEvents(tenant.With(ctx, Harbour))
	staff, err := factories.UserFactory.Sequence(
		map[string]any{models.UserColName: "Katherine Johnson", models.UserColEmail: "katherine.johnson@harbour.test", models.UserColRole: "admin"},
		map[string]any{models.UserColName: "Hedy Lamarr", models.UserColEmail: "hedy.lamarr@harbour.test", models.UserColRole: "agent"},
	).Count(2).Create(ctx)
	if err != nil {
		return err
	}
	customers, err := factories.CustomerFactory.Count(30).Create(ctx)
	if err != nil {
		return err
	}
	tickets := factories.TicketFactory.
		State(func(f *factory.F, t *models.Ticket) {
			t.CustomerID = customers[f.IntN(len(customers))].ID
			if f.IntN(4) > 0 {
				t.AgentID = &staff[f.IntN(len(staff))].ID
			}
		}).
		Has(factory.Children(models.TicketRel.Replies, factories.ReplyFactory.Count(3)))
	if _, err := tickets.Count(28).Create(ctx); err != nil {
		return err
	}
	if _, err := tickets.Count(4).State("late").Create(ctx); err != nil {
		return err
	}
	_, err = tickets.Count(8).State("solved").Create(ctx)
	return err
}
