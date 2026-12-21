package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_093928_create_refunds_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Create(ctx, "refunds", func(t *schema.Blueprint) {
				t.ID()
				t.ForeignID("ticket_id").Constrained().CascadeOnDelete()
				t.ForeignID("agent_id").Nullable().Constrained("users").NullOnDelete() // who asked
				t.Integer("amount")                                                    // in cents: 4500 is 45.00 euros
				t.Text("reason")
				t.String("status", 20).Default("waiting").Index() // waiting, approved, paid, declined, withdrawn
				t.String("run_id").Nullable()                     // the workflow run that takes it to the end
				t.ForeignID("decided_by").Nullable().Constrained("users").NullOnDelete()
				t.Timestamp("decided_at").Nullable()
				t.String("payment").Nullable() // the bank's reference
				t.Timestamp("paid_at").Nullable()
				t.Timestamps()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.DropIfExists(ctx, "refunds")
		},
	)
}
