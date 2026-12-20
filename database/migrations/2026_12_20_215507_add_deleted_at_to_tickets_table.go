package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_20_215507_add_deleted_at_to_tickets_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "tickets", func(t *schema.Blueprint) {
				t.SoftDeletes() // deleted_at: set when a ticket goes to the bin
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "tickets", func(t *schema.Blueprint) {
				t.DropSoftDeletes()
			})
		},
	)
}
