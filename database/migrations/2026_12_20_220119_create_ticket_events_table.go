package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_20_220119_create_ticket_events_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Create(ctx, "ticket_events", func(t *schema.Blueprint) {
				t.ID()
				t.ForeignID("ticket_id").Constrained().CascadeOnDelete()
				t.ForeignID("user_id").Nullable().Constrained().NullOnDelete() // who did it; null: the system or a customer
				t.String("what", 20)                                           // opened, status, priority, agent, bin, restored
				t.String("from", 60).Nullable()
				t.String("to", 60).Nullable()
				t.Timestamps()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.DropIfExists(ctx, "ticket_events")
		},
	)
}
