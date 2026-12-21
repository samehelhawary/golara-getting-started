package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/query"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_121715_create_desk_rules_table",
		// Run the migrations: the deadline rules and the holidays move from
		// the code (app/deadline) to the database, where managers change
		// them (episode 64). They start as they were.
		func(ctx context.Context, s *schema.Builder) error {
			if err := s.Create(ctx, "desk_rules", func(t *schema.Blueprint) {
				t.ID()
				t.Integer("urgent") // working hours to answer
				t.Integer("high")
				t.Integer("normal")
				t.Integer("low")
				t.Integer("opens") // the hour the shop opens, 8 for 8:00
				t.Integer("closes")
				t.ForeignID("updated_by").Nullable().Constrained("users").NullOnDelete()
				t.Timestamps()
			}); err != nil {
				return err
			}
			if err := s.Create(ctx, "holidays", func(t *schema.Blueprint) {
				t.ID()
				t.Date("date").Unique()
				t.String("name", 60)
				t.Timestamps()
			}); err != nil {
				return err
			}
			conn := s.Connection()
			if err := query.Table(conn, "desk_rules").Insert(ctx, map[string]any{
				"urgent": 2, "high": 8, "normal": 10, "low": 30, "opens": 8, "closes": 18,
			}); err != nil {
				return err
			}
			return query.Table(conn, "holidays").Insert(ctx,
				map[string]any{"date": "2026-12-25", "name": "Christmas Day"},
				map[string]any{"date": "2027-01-01", "name": "New Year's Day"},
			)
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			if err := s.DropIfExists(ctx, "holidays"); err != nil {
				return err
			}
			return s.DropIfExists(ctx, "desk_rules")
		},
	)
}
