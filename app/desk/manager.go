package desk

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/query"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/feature"

	"helpdesk/app/enums"
	"helpdesk/app/models"
	"helpdesk/app/tenant"
)

// Dashboard is what the managers see first (episode 63). Its JSON is the
// props of the React page.
type Dashboard struct {
	Open        int64      `json:"open"`
	Late        int64      `json:"late"`
	SolvedWeek  int64      `json:"solved_week"`
	FirstAnswer int64      `json:"first_answer_minutes"` // the median of the last 7 days; 0 without answers
	Days        []Day      `json:"days"`
	Priorities  []Priority `json:"priorities"`
}

// Day is one day of the chart.
type Day struct {
	Date string `json:"date"` // 2026-12-21
	New  int    `json:"new"`
}

// Priority is how many open tickets have this priority.
type Priority struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Open  int64  `json:"open"`
}

// ChartDays is how many days the chart shows, today included.
const ChartDays = 28

// ManagerDashboard counts the dashboard's numbers at now.
func ManagerDashboard(ctx context.Context, now time.Time) (Dashboard, error) {
	conn, err := database.ManagerFrom(ctx).Connection()
	if err != nil {
		return Dashboard{}, err
	}
	n, err := CountNumbers(ctx, now)
	if err != nil {
		return Dashboard{}, err
	}
	d := Dashboard{Open: n.Open, Late: n.Late}
	weekAgo := now.AddDate(0, 0, -7)

	// Solved in the last 7 days.
	if d.SolvedWeek, err = strata.Query[*models.Ticket](ctx).Where(models.TicketColSolvedAt, ">=", weekAgo).Count(ctx); err != nil {
		return Dashboard{}, err
	}

	// New tickets per day: the days before today from the reporting
	// database (episode 69), which reports:days fills every night; today,
	// still going, from the tickets.
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	first := today.AddDate(0, 0, -(ChartDays - 1))
	reports, err := strata.Query[*models.DayReport](ctx).Where(models.DayReportColDay, ">=", first.Format(time.DateOnly)).Get(ctx)
	if err != nil {
		return Dashboard{}, err
	}
	opened, err := perDay(ctx, "created_at", today, today.AddDate(0, 0, 1))
	if err != nil {
		return Dashboard{}, err
	}
	for _, r := range reports {
		opened[r.Day] = r.Opened
	}
	for i := range ChartDays {
		date := first.AddDate(0, 0, i).Format(time.DateOnly)
		d.Days = append(d.Days, Day{Date: date, New: opened[date]})
	}

	// Open tickets by priority, most urgent first.
	rows, err := tenant.Where(ctx, query.Table(conn, "tickets"), "shop_id").WhereNull("deleted_at").Where("status", "<>", "solved").
		Select("priority").SelectRaw("count(*) as open").GroupBy("priority").Get(ctx)
	if err != nil {
		return Dashboard{}, err
	}
	open := map[string]int64{}
	for _, row := range rows {
		p, _ := row.Value("priority").(string)
		open[p], _ = row.Value("open").(int64)
	}
	for _, p := range []enums.Priority{enums.PriorityUrgent, enums.PriorityHigh, enums.PriorityNormal, enums.PriorityLow} {
		d.Priorities = append(d.Priorities, Priority{Name: string(p), Label: p.Label(), Open: open[string(p)]})
	}

	d.FirstAnswer, err = firstAnswer(ctx, conn, weekAgo)
	return d, err
}

// firstAnswer is the median time, in minutes, from a new ticket to the
// team's first reply, over the tickets opened since since.
//
// The earliest reply is found here, not with min() in SQL: an aggregate
// has no column type, and SQLite returns it as text, not as a time.
func firstAnswer(ctx context.Context, conn *database.Connection, since time.Time) (int64, error) {
	rows, err := tenant.Where(ctx, query.Table(conn, "replies"), "tickets.shop_id").
		Join("tickets", "tickets.id", "=", "replies.ticket_id").
		WhereNull("tickets.deleted_at").
		WhereNotNull("replies.user_id").
		Where("tickets.created_at", ">=", since).
		Select("replies.ticket_id", "tickets.created_at as opened", "replies.created_at as answered").
		Get(ctx)
	if err != nil {
		return 0, err
	}
	first := map[int64]time.Duration{}
	for _, row := range rows {
		id, _ := row.Value("ticket_id").(int64)
		opened, _ := row.Value("opened").(time.Time)
		answered, _ := row.Value("answered").(time.Time)
		if wait, seen := first[id]; !seen || answered.Sub(opened) < wait {
			first[id] = answered.Sub(opened)
		}
	}
	if len(first) == 0 {
		return 0, nil
	}
	waits := slices.Sorted(maps.Values(first))
	return int64(waits[len(waits)/2] / time.Minute), nil
}

// AgentRow is one line of the managers' agents page.
type AgentRow struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	Open       int64  `json:"open"`
	Late       int64  `json:"late"`
	SolvedWeek int64  `json:"solved_week"`
	// Suggestions is whether the agent has suggested replies (episode 68).
	Suggestions bool `json:"suggestions"`
}

// AgentRows is every agent with their open, late and recently solved
// tickets, the busiest first.
func AgentRows(ctx context.Context, now time.Time) ([]AgentRow, error) {
	staff, err := strata.Query[*models.User](ctx).WhereIn(models.UserColRole, []any{enums.RoleAgent, enums.RoleAdmin}).OrderBy(models.UserColName).Get(ctx)
	if err != nil {
		return nil, err
	}
	loads, err := Workload(ctx, now)
	if err != nil {
		return nil, err
	}
	conn, err := database.ManagerFrom(ctx).Connection()
	if err != nil {
		return nil, err
	}
	rows, err := tenant.Where(ctx, query.Table(conn, "tickets"), "shop_id").WhereNull("deleted_at").WhereNotNull("agent_id").
		Where("solved_at", ">=", now.AddDate(0, 0, -7)).
		Select("agent_id").SelectRaw("count(*) as solved").GroupBy("agent_id").Get(ctx)
	if err != nil {
		return nil, err
	}
	solved := map[int64]int64{}
	for _, row := range rows {
		id, _ := row.Value("agent_id").(int64)
		solved[id], _ = row.Value("solved").(int64)
	}
	out := make([]AgentRow, 0, len(staff))
	for _, u := range staff {
		l := loads[u.ID]
		out = append(out, AgentRow{ID: u.ID, Name: u.Name, Role: u.Role.Label(), Open: l.Open, Late: l.Late, SolvedWeek: solved[u.ID],
			Suggestions: feature.For(u).Active(ctx, SuggestedReplies)})
	}
	slices.SortStableFunc(out, func(a, b AgentRow) int { return int(b.Open - a.Open) })
	return out, nil
}
