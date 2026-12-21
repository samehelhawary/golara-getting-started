package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_041023_add_role_to_users_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "users", func(t *schema.Blueprint) {
				// Everyone who signs up is a customer; agents and admins are
				// made by an admin.
				t.String("role", 20).Default("customer").Index()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "users", func(t *schema.Blueprint) {
				t.DropIndex("users_role_index")
				t.DropColumn("role")
			})
		},
	)
}
