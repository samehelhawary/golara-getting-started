package commands

import (
	"context"
	"strconv"

	"github.com/samehelhawary/golara-framework/console"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/desk"
	"helpdesk/app/tenant"
)

// ReportDays writes the day reports of every shop into the reporting
// database (episode 69). The scheduler runs it every night for yesterday;
// --days=28 fills the dashboard's four weeks.
type ReportDays struct{}

// Signature is the name and the options of the command.
func (ReportDays) Signature() string {
	return "reports:days {--days=1 : How many days before today to report}"
}

// Description is what the command does, in the list of commands.
func (ReportDays) Description() string {
	return "Write each shop's day reports into the reporting database"
}

// Handle reports each shop in turn.
func (ReportDays) Handle(ctx context.Context, io *console.IO) error {
	days, err := strconv.Atoi(io.Option("days"))
	if err != nil || days < 1 {
		return console.Fail("--days must be a positive number, got %q", io.Option("days"))
	}
	return tenant.Each(ctx, func(ctx context.Context, shop string) error {
		n, err := desk.ReportDays(ctx, chrono.Now(ctx), days)
		if err != nil {
			return err
		}
		io.Components().TwoColumnDetail(shop, strconv.Itoa(n)+" days")
		return nil
	})
}
