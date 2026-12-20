package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_20_204524_create_tickets_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Create(ctx, "tickets", func(t *schema.Blueprint) {
				t.ID().From(1001) // ticket numbers start at 1001
				t.ForeignID("customer_id").Constrained().RestrictOnDelete()
				t.ForeignID("agent_id").Nullable().Constrained("users").NullOnDelete()
				t.String("subject", 120)
				t.String("priority", 10).Default("normal")
				t.String("status", 10).Default("new")
				t.Timestamp("due_at")
				t.Timestamp("solved_at").Nullable()
				t.Timestamps()

				t.Index([]string{"status", "due_at"}) // the list: open tickets, soonest first
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.DropIfExists(ctx, "tickets")
		},
	)
}
