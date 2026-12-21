package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_112613_add_company_to_customers_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "customers", func(t *schema.Blueprint) {
				// From the company directory (episode 61): empty until it
				// answered, or when it doesn't know the address.
				t.String("company").Nullable()
				t.String("time_zone", 64).Nullable() // "Europe/London"
				t.Timestamp("looked_up_at").Nullable()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "customers", func(t *schema.Blueprint) {
				t.DropColumn("company", "time_zone", "looked_up_at")
			})
		},
	)
}
