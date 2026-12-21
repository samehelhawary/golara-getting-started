package desk

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/query"
	"github.com/samehelhawary/golara-framework/database/strata"

	"helpdesk/app/models"
	"helpdesk/app/tenant"
)

// ReportDays writes the day reports of the context's shop for the days
// days before today, in the reporting database (episode 69): the tickets
// are counted in the desk's database, and the counts saved in the other.
// It returns how many days it wrote.
func ReportDays(ctx context.Context, now time.Time, days int) (int, error) {
	shop, ok := tenant.ShopID(ctx)
	if !ok {
		return 0, tenant.ErrNoShop
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	first := today.AddDate(0, 0, -days)
	opened, err := perDay(ctx, "created_at", first, today)
	if err != nil {
		return 0, err
	}
	solved, err := perDay(ctx, "solved_at", first, today)
	if err != nil {
		return 0, err
	}

	// One transaction, on the reporting connection: the old reports of
	// these days go, the new ones come, or nothing changes.
	reporting, err := database.ManagerFrom(ctx).Connection("reporting")
	if err != nil {
		return 0, err
	}
	err = reporting.Transaction(ctx, func(ctx context.Context) error {
		if _, err := strata.Query[*models.DayReport](ctx).
			Where(models.DayReportColDay, ">=", first.Format(time.DateOnly)).
			Where(models.DayReportColDay, "<", today.Format(time.DateOnly)).
			Delete(ctx); err != nil {
			return err
		}
		for i := range days {
			day := first.AddDate(0, 0, i).Format(time.DateOnly)
			r := &models.DayReport{ShopID: shop, Day: day, Opened: opened[day], Solved: solved[day]}
			if err := strata.Save(ctx, r); err != nil {
				return err
			}
		}
		return nil
	})
	return days, err
}

// perDay counts the shop's tickets by the day of a time column, between
// from and to. The times come back and are counted here, so the same code
// works on every database.
func perDay(ctx context.Context, column string, from, to time.Time) (map[string]int, error) {
	conn, err := database.ManagerFrom(ctx).Connection()
	if err != nil {
		return nil, err
	}
	times, err := tenant.Where(ctx, query.Table(conn, "tickets"), "shop_id").WhereNull("deleted_at").
		Where(column, ">=", from).Where(column, "<", to).Pluck(ctx, column)
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	for _, v := range times {
		if t, ok := v.(time.Time); ok {
			out[t.In(from.Location()).Format(time.DateOnly)]++
		}
	}
	return out, nil
}
