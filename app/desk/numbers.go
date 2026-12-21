// Package desk asks the database the questions of the help desk.
package desk

import (
	"context"
	"strconv"
	"time"

	"github.com/samehelhawary/golara-framework/cache"
	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/query"

	"helpdesk/app/models"
	"helpdesk/app/tenant"
)

// Numbers are the counts at the top of the ticket list.
type Numbers struct {
	Open        int64 `json:"open"` // not solved yet
	Late        int64 `json:"late"` // not solved, and past their deadline
	SolvedToday int64 `json:"solved_today"`
}

// NumbersFor is how long the desk's numbers are remembered. A new or
// changed ticket forgets them at once (models.TicketObserver); the minute
// is for tickets that turn late on their own.
const NumbersFor = time.Minute

// CachedNumbers returns the desk's numbers from the cache, counting them
// when they aren't there (episode 51).
func CachedNumbers(ctx context.Context, now time.Time) (Numbers, error) {
	counts, err := models.TicketCounts(ctx)
	if err != nil {
		return Numbers{}, err
	}
	// One entry per shop (episode 69): the key names it.
	shop, _ := tenant.ShopID(ctx)
	return cache.Remember(ctx, counts, "desk:numbers:"+strconv.FormatInt(shop, 10), NumbersFor, func(ctx context.Context) (Numbers, error) {
		return CountNumbers(ctx, now)
	})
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
	// Nor does it know the shop's scope (episode 69): tenant.Where adds it.
	row, _, err := tenant.Where(ctx, query.Table(conn, "tickets"), "shop_id").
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
