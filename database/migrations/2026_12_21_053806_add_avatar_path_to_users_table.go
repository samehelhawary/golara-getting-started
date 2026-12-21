package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_053806_add_avatar_path_to_users_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "users", func(t *schema.Blueprint) {
				// Where the photo is on the public disk: avatars/aB3...jpg.
				// Empty: the initials show instead.
				t.String("avatar_path").Nullable()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "users", func(t *schema.Blueprint) {
				t.DropColumn("avatar_path")
			})
		},
	)
}
