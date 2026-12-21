package seeders

import (
	"context"
	"math/rand/v2"
	"time"

	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/query"
	"github.com/samehelhawary/golara-framework/database/seed"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/models"
	"helpdesk/database/factories"
)

func init() { seed.Register("HistorySeeder", HistorySeeder{}) }

// HistorySeeder gives the managers' dashboard a past (episode 63): the
// four weeks before the busy week, every ticket answered and solved.
// Weekdays are busier than weekends.
type HistorySeeder struct{}

// Run seeds the solved tickets, each with the customer's message and the
// team's answer.
func (HistorySeeder) Run(ctx context.Context) error {
	ctx = strata.WithoutEvents(ctx)
	customers, err := strata.Query[*models.Customer](ctx).Get(ctx)
	if err != nil || len(customers) == 0 {
		return err
	}
	agents, err := strata.Query[*models.User](ctx).Where(models.UserColRole, "<>", "customer").Get(ctx)
	if err != nil || len(agents) == 0 {
		return err
	}
	conn, err := database.ManagerFrom(ctx).Connection()
	if err != nil {
		return err
	}
	today := chrono.Now(ctx).Truncate(24 * time.Hour)
	for ago := 31; ago >= 4; ago-- {
		day := today.AddDate(0, 0, -ago)
		n := between(26, 44)
		if wd := day.Weekday(); wd == time.Saturday || wd == time.Sunday {
			n = between(8, 16)
		}
		for range n {
			created := day.Add(time.Duration(between(7*60, 21*60)) * time.Minute)
			answered := created.Add(time.Duration(between(10, 6*60)) * time.Minute)
			solved := answered.Add(time.Duration(between(20, 26*60)) * time.Minute)
			agent := agents[rand.IntN(len(agents))]
			t, err := factories.TicketFactory.State("solved").CreateOne(ctx, func(t *models.Ticket) {
				t.CustomerID = customers[rand.IntN(len(customers))].ID
				t.AgentID = &agent.ID
				t.CreatedAt, t.UpdatedAt = created, solved
				t.SolvedAt, t.DueAt = &solved, answered.Add(time.Hour)
			})
			if err != nil {
				return err
			}
			if err := query.Table(conn, "replies").Insert(ctx,
				map[string]any{"ticket_id": t.ID, "user_id": nil, "body": customerQuestions[rand.IntN(len(customerQuestions))], "created_at": created, "updated_at": created},
				map[string]any{"ticket_id": t.ID, "user_id": agent.ID, "body": teamAnswers[rand.IntN(len(teamAnswers))], "created_at": answered, "updated_at": answered},
			); err != nil {
				return err
			}
		}
	}
	return nil
}

// between is a whole number from lo to hi.
func between(lo, hi int) int { return lo + rand.IntN(hi-lo+1) }

var customerQuestions = []string{
	"My order hasn't arrived yet. Can you check where it is?",
	"The brakes squeak since the first ride. Is that normal?",
	"Can I swap the helmet for a bigger size?",
}

var teamAnswers = []string{
	"Thanks for writing. It left our warehouse yesterday; here is the tracking link.",
	"A little squeak is normal for new pads; it goes after about 50 km. If not, bring it in.",
	"Of course. Send it back with the form in the box and we send the bigger one today.",
}
