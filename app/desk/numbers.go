// Package desk asks the database the questions of the help desk.
package desk

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/query"
)

// Numbers are the counts at the top of the ticket list.
type Numbers struct {
	Open        int64 // not solved yet
	Late        int64 // not solved, and past their deadline
	SolvedToday int64
}

// CountNumbers counts all three in one query: each sum counts the rows
// that match its condition.
func CountNumbers(ctx context.Context, now time.Time) (Numbers, error) {
	conn, err := database.ManagerFrom(ctx).Connection()
	if err != nil {
		return Numbers{}, err
	}
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// The query builder knows nothing about models, so it doesn't leave out
	// the tickets in the bin by itself: Strata queries do, this one must.
	row, _, err := query.Table(conn, "tickets").
		WhereNull("deleted_at").
		SelectRaw("coalesce(sum(case when status <> 'solved' then 1 else 0 end), 0) as open").
		SelectRaw("coalesce(sum(case when status <> 'solved' and due_at < ? then 1 else 0 end), 0) as late", now).
		SelectRaw("coalesce(sum(case when solved_at >= ? then 1 else 0 end), 0) as solved_today", midnight).
		First(ctx)
	if err != nil {
		return Numbers{}, err
	}
	var n Numbers
	n.Open, _ = row.Value("open").(int64)
	n.Late, _ = row.Value("late").(int64)
	n.SolvedToday, _ = row.Value("solved_today").(int64)
	return n, nil
}
