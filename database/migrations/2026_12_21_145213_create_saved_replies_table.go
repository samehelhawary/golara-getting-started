package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_145213_create_saved_replies_table",
		// Run the migrations: the saved replies a shop's managers write
		// (episode 70), Katana templates kept as text.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Create(ctx, "saved_replies", func(t *schema.Blueprint) {
				t.ID()
				t.ForeignID("shop_id").Constrained().CascadeOnDelete()
				t.String("name", 60)
				t.Text("body")
				t.Timestamps()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.DropIfExists(ctx, "saved_replies")
		},
	)
}
