package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_040155_add_user_id_to_customers_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "customers", func(t *schema.Blueprint) {
				// The customer's account, once they have one and confirmed their
				// address. A customer who only sends tickets by mail has none.
				t.ForeignID("user_id").Nullable().Unique().Constrained().NullOnDelete()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "customers", func(t *schema.Blueprint) {
				t.DropConstrainedForeignID("user_id")
			})
		},
	)
}
