package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_052135_add_disk_to_attachments_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "attachments", func(t *schema.Blueprint) {
				// The disk the file is on. The files sent before S3 stay on
				// the local disk, so the rows already there get "local".
				t.String("disk", 20).Default("local").After("reply_id")
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "attachments", func(t *schema.Blueprint) {
				t.DropColumn("disk")
			})
		},
	)
}
