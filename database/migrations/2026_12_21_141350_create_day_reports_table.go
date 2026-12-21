package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_141350_create_day_reports_table",
		// Run the migrations, in the reporting database (episode 69). The
		// reports are made again from the tickets by reports:days, and
		// migrate:fresh leaves this database alone: the table starts empty.
		func(ctx context.Context, s *schema.Builder) error {
			if err := s.DropIfExists(ctx, "day_reports"); err != nil {
				return err
			}
			return s.Create(ctx, "day_reports", func(t *schema.Blueprint) {
				t.ID()
				t.UnsignedBigInteger("shop_id") // no foreign key: the shops are in the other database
				t.String("day", 10)             // 2026-12-21
				t.Integer("opened")
				t.Integer("solved")
				t.Timestamps()
				t.Unique([]string{"shop_id", "day"})
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.DropIfExists(ctx, "day_reports")
		},
		migrate.Connection("reporting"),
	)
}
