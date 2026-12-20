package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_20_211805_create_replies_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Create(ctx, "replies", func(t *schema.Blueprint) {
				t.ID()
				t.ForeignID("ticket_id").Constrained().CascadeOnDelete()       // a deleted ticket takes its replies along
				t.ForeignID("user_id").Nullable().Constrained().NullOnDelete() // an agent, or nil when the customer wrote
				t.Text("body")
				t.Timestamps()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.DropIfExists(ctx, "replies")
		},
	)
}
