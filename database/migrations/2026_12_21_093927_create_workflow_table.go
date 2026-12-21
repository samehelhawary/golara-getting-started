package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
	"github.com/samehelhawary/golara-framework/workflow"
)

func init() {
	migrate.Register("2026_12_21_093927_create_workflow_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return workflow.CreateTables(ctx, s, "workflow_")
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return workflow.DropTables(ctx, s, "workflow_")
		},
	)
}
