package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_044245_create_attachments_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Create(ctx, "attachments", func(t *schema.Blueprint) {
				t.ID()
				t.ForeignID("ticket_id").Constrained().CascadeOnDelete()
				t.ForeignID("reply_id").Nullable().Constrained().CascadeOnDelete()
				t.String("name")           // the name on the customer's computer
				t.String("path")           // where it is on the disk: tickets/1048/aB3...jpg
				t.String("mime_type", 100) // from the content, not the name
				t.UnsignedBigInteger("size")
				t.Timestamps()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.DropIfExists(ctx, "attachments")
		},
	)
}
