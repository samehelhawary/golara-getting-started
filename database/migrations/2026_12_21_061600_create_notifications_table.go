package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_061600_create_notifications_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Create(ctx, "notifications", func(t *schema.Blueprint) {
				t.UUID("id").Primary()
				t.String("type")
				t.Morphs("notifiable")
				t.Text("data")
				t.Timestamp("read_at").Nullable()
				t.Timestamps()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.DropIfExists(ctx, "notifications")
		},
	)
}
