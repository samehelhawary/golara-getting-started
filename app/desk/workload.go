package desk

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/query"

	"helpdesk/app/tenant"
)

// Load is how many open tickets an agent has, and how many of them are
// late.
type Load struct {
	Open int64
	Late int64
}

// Workload counts every agent's open and late tickets in one grouped
// query, by agent id.
func Workload(ctx context.Context, now time.Time) (map[int64]Load, error) {
	conn, err := database.ManagerFrom(ctx).Connection()
	if err != nil {
		return nil, err
	}
	rows, err := tenant.Where(ctx, query.Table(conn, "tickets"), "shop_id").
		WhereNull("deleted_at").
		WhereNotNull("agent_id").
		Where("status", "<>", "solved").
		Select("agent_id").
		SelectRaw("count(*) as open").
		SelectRaw("coalesce(sum(case when due_at < ? then 1 else 0 end), 0) as late", now).
		GroupBy("agent_id").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	loads := make(map[int64]Load, len(rows))
	for _, row := range rows {
		id, _ := row.Value("agent_id").(int64)
		open, _ := row.Value("open").(int64)
		late, _ := row.Value("late").(int64)
		loads[id] = Load{Open: open, Late: late}
	}
	return loads, nil
}
