package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_162325_add_reminded_at_to_tickets_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			// When the customer was last reminded of a waiting ticket
			// (episode 74).
			return s.Table(ctx, "tickets", func(t *schema.Blueprint) {
				t.Timestamp("reminded_at").Nullable()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "tickets", func(t *schema.Blueprint) {
				t.DropColumn("reminded_at")
			})
		},
	)
}
