package routes

import (
	"context"
	"math/rand/v2"
	"time"

	"github.com/samehelhawary/golara-framework/console"
	"github.com/samehelhawary/golara-framework/contrib/wsserver"
	"github.com/samehelhawary/golara-framework/log"
	"github.com/samehelhawary/golara-framework/schedule"

	"helpdesk/app/console/commands"
	"helpdesk/app/desk"
	"helpdesk/app/tenant"
)

// quotes are what inspire prints.
var quotes = []string{
	"Simplicity is the ultimate sophistication. - Leonardo da Vinci",
	"Well begun is half done. - Aristotle",
	"Clear is better than clever. - Rob Pike",
	"Act only according to that maxim whereby you can, at the same time, will that it should become a universal law. - Immanuel Kant",
	"The only way to do great work is to love what you do. - Steve Jobs",
}

// Commands returns the application's console commands: the source
// framework's routes/console.php. make:command writes command types
// into app/console/commands; list them here.
func Commands() []console.Command {
	return []console.Command{
		console.NewClosure("inspire", func(_ context.Context, io *console.IO) error {
			io.Comment(quotes[rand.IntN(len(quotes))]) //nolint:gosec // a quote, not a secret
			return nil
		}).Describe("Display an inspiring quote"),
		commands.CloseStaleTickets{},
		commands.ReportDays{},
		commands.ReencryptSecrets{},
		commands.RemindWaiting{},
		commands.LookUpCustomers{},
		commands.PrintTickets{},
		commands.WatchTakes{},
		// The WebSocket server, "golara dock:add websockets" runs it (episode 54).
		wsserver.Command(),
	}
}

// Schedule defines the application's scheduled tasks; run them with
// "schedule:work" or a cron entry calling "schedule:run" every minute.
func Schedule(s *schedule.Schedule) {
	// Tickets that have been in the bin for 30 days are deleted for good.
	s.Command("model:prune").Daily()

	// API tokens that expired a day ago leave the table (episode 60).
	s.Command("tokens:prune-expired", "--hours=24").Daily()

	// Tickets that waited two weeks for their customer are closed, with no
	// one to answer the question: --force.
	// A week without an answer: the customer gets a reminder (episode 74).
	s.Command("tickets:remind").DailyAt("09:00").OnOneServer()
	s.Command("tickets:close-stale", "--force").DailyAt("06:00").OnOneServer()
	// Yesterday's numbers into the reporting database (episode 69).
	s.Command("reports:days").DailyAt("00:15").OnOneServer()

	// Agents hear about their tickets half an hour before the deadline,
	// and again when one turns late.
	// Each shop in turn (episode 69): outside a request there is no shop,
	// and the tickets' scope finds nothing without one.
	s.Call(func(ctx context.Context) error {
		return tenant.Each(ctx, func(ctx context.Context, shop string) error {
			n, err := desk.WarnDeadlines(ctx)
			if n > 0 {
				log.Info(ctx, "deadline warnings sent", "count", n, "shop", shop)
			}
			return err
		})
	}).Name("deadline-warnings").EveryMinute().WithoutOverlapping(5 * time.Minute).OnOneServer()

	// Each agent's morning mail, before the shop opens at 8.
	s.Call(func(ctx context.Context) error {
		return tenant.Each(ctx, func(ctx context.Context, shop string) error {
			n, err := desk.SendDigests(ctx)
			log.Info(ctx, "digests queued", "count", n, "shop", shop)
			return err
		})
	}).Name("morning-digest").Weekdays().DailyAt("07:30").OnOneServer()
}
