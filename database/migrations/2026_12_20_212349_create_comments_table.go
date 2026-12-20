package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_20_212349_create_comments_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Create(ctx, "comments", func(t *schema.Blueprint) {
				t.ID()
				t.Morphs("commentable") // commentable_type ("ticket" or "customer") and commentable_id
				t.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
				t.Text("body")
				t.Timestamps()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.DropIfExists(ctx, "comments")
		},
	)
}
