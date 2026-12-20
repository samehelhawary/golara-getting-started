package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_20_212347_create_tags_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			if err := s.Create(ctx, "tags", func(t *schema.Blueprint) {
				t.ID()
				t.String("name", 40).Unique()
				t.Timestamps()
			}); err != nil {
				return err
			}
			// The pivot table: one row for each tag on each ticket.
			return s.Create(ctx, "tag_ticket", func(t *schema.Blueprint) {
				t.ForeignID("tag_id").Constrained().CascadeOnDelete()
				t.ForeignID("ticket_id").Constrained().CascadeOnDelete()
				t.Primary([]string{"tag_id", "ticket_id"})
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			if err := s.DropIfExists(ctx, "tag_ticket"); err != nil {
				return err
			}
			return s.DropIfExists(ctx, "tags")
		},
	)
}
