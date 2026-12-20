package seeders

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/seed"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/factory"

	"helpdesk/app/models"
	"helpdesk/database/factories"
)

func init() { seed.Register("TicketSeeder", TicketSeeder{}) }

// TicketSeeder fills the desk with a busy week: 120 customers and 300
// tickets with conversations and tags, spread over the existing agents.
type TicketSeeder struct{}

// Run seeds the tickets.
func (TicketSeeder) Run(ctx context.Context) error {
	// Fake tickets have no real history: no observer runs while seeding.
	ctx = strata.WithoutEvents(ctx)
	customers, err := factories.CustomerFactory.Count(120).Create(ctx)
	if err != nil {
		return err
	}
	agents, err := strata.Query[*models.User](ctx).Get(ctx)
	if err != nil {
		return err
	}
	tags, err := factories.TagFactory.ForEachSequence(tagStates()...).Create(ctx)
	if err != nil {
		return err
	}

	tickets := factories.TicketFactory.
		// Each ticket picks its own customer and, mostly, an agent.
		State(func(f *factory.F, t *models.Ticket) {
			t.CustomerID = customers[f.IntN(len(customers))].ID
			if len(agents) > 0 && f.IntN(5) > 0 {
				t.AgentID = &agents[f.IntN(len(agents))].ID
			}
		}).
		// A conversation of three messages: customer, team, customer.
		Has(factory.Children(models.TicketRel.Replies, factories.ReplyFactory.Count(3))).
		// Up to two tags.
		AfterCreating(func(ctx context.Context, t *models.Ticket) error {
			n := len(t.Subject) % 3
			ids := make([]int64, 0, n)
			for i := range n {
				ids = append(ids, tags[(int(t.ID)+i*3)%len(tags)].ID)
			}
			return models.TicketRel.Tags.Attach(ctx, t, ids, nil)
		})

	// 240 open, of which some late, and 60 solved.
	if _, err := tickets.Count(220).Create(ctx); err != nil {
		return err
	}
	if _, err := tickets.Count(20).State("late").Create(ctx); err != nil {
		return err
	}
	_, err = tickets.Count(60).State("solved").Create(ctx)
	return err
}

// tagStates is one state per tag word, for ForEachSequence.
func tagStates() []any {
	states := make([]any, len(factories.TagWords))
	for i, w := range factories.TagWords {
		states[i] = map[string]any{models.TagColName: w}
	}
	return states
}
