package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_21_041951_create_social_accounts_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Create(ctx, "social_accounts", func(t *schema.Blueprint) {
				t.ID()
				t.ForeignID("user_id").Constrained().CascadeOnDelete()
				t.String("provider")         // "oidc": the company sign-in
				t.String("provider_user_id") // who they are there
				t.Timestamps()
				t.Unique([]string{"provider", "provider_user_id"})
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.DropIfExists(ctx, "social_accounts")
		},
	)
}
