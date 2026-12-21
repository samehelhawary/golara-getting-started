package seeders

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/seed"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/desk"
	"helpdesk/app/tenant"
)

func init() { seed.Register("ReportsSeeder", ReportsSeeder{}) }

// ReportsSeeder writes the day reports of the seeded weeks (episode 69),
// as reports:days --days=27 does: the dashboard's chart is full at once.
type ReportsSeeder struct{}

// Run reports every shop.
func (ReportsSeeder) Run(ctx context.Context) error {
	return tenant.Each(ctx, func(ctx context.Context, _ string) error {
		_, err := desk.ReportDays(ctx, chrono.Now(ctx), 27)
		return err
	})
}
