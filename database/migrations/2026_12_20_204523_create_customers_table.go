package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_20_204523_create_customers_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Create(ctx, "customers", func(t *schema.Blueprint) {
				t.ID()
				t.String("name")
				t.String("email").Unique()
				t.String("phone", 30).Nullable()
				t.Timestamps()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.DropIfExists(ctx, "customers")
		},
	)
}
