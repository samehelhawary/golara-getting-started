package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/query"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_135811_create_shops_table",
		// Run the migrations: the desk serves two shops (episode 69). Every
		// ticket and every user belongs to one; what exists belongs to
		// Northlight Bikes, the first.
		func(ctx context.Context, s *schema.Builder) error {
			if err := s.Create(ctx, "shops", func(t *schema.Blueprint) {
				t.ID()
				t.String("name", 60)
				t.String("host", 30).Unique() // harbour: harbour.localhost, harbour.example.com
				t.Timestamps()
			}); err != nil {
				return err
			}
			if err := query.Table(s.Connection(), "shops").Insert(ctx,
				map[string]any{"name": "Northlight Bikes", "host": "northlight"},
				map[string]any{"name": "Harbour Cycles", "host": "harbour"},
			); err != nil {
				return err
			}
			for _, table := range []string{"tickets", "users"} {
				if err := s.Table(ctx, table, func(t *schema.Blueprint) {
					t.ForeignID("shop_id").Default(1).Constrained().RestrictOnDelete()
				}); err != nil {
					return err
				}
			}
			return nil
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			for _, table := range []string{"tickets", "users"} {
				if err := s.Table(ctx, table, func(t *schema.Blueprint) {
					t.DropConstrainedForeignID("shop_id")
				}); err != nil {
					return err
				}
			}
			return s.DropIfExists(ctx, "shops")
		},
	)
}
