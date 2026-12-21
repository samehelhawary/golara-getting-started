package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_133851_create_features_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Create(ctx, "features", func(t *schema.Blueprint) {
				t.ID()
				t.String("name")
				t.String("scope")
				t.Text("value")
				t.Timestamps()
				t.Unique([]string{"name", "scope"})
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.DropIfExists(ctx, "features")
		},
	)
}
