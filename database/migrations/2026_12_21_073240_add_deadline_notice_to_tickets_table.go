package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_073240_add_deadline_notice_to_tickets_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "tickets", func(t *schema.Blueprint) {
				// The last deadline warning the agent got: "soon" or
				// "late"; NULL: none yet.
				t.String("deadline_notice", 10).Nullable()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "tickets", func(t *schema.Blueprint) {
				t.DropColumn("deadline_notice")
			})
		},
	)
}
