package desk

import (
	"context"
	"fmt"
	"time"

	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/strata"

	"helpdesk/app/deadline"
	"helpdesk/app/models"
)

// Status is the public status page (episode 65): whether the shop is open,
// what it promises, and how it did this week.
type Status struct {
	OpenNow     bool       `json:"open_now"`
	Opens       time.Time  `json:"opens"`  // the next opening, when closed
	Closes      time.Time  `json:"closes"` // today's closing, when open
	Promises    []Promised `json:"promises"`
	FirstAnswer int64      `json:"first_answer_minutes"` // median of the last 7 days
	SolvedWeek  int64      `json:"solved_week"`
	Holidays    []Closed   `json:"holidays"` // the next three
	At          time.Time  `json:"at"`
}

// Closed is a holiday ahead.
type Closed struct {
	Date string `json:"date"` // 2026-12-25
	Name string `json:"name"`
}

// Promised is how fast one priority gets its first answer.
type Promised struct {
	Priority string `json:"priority"`
	Within   string `json:"within"`
}

// ShopStatus works out the status page at now.
func ShopStatus(ctx context.Context, now time.Time) (Status, error) {
	p, err := Policy(ctx)
	if err != nil {
		return Status{}, err
	}
	s := Status{At: now}
	today := func(hour int) time.Time {
		return time.Date(now.Year(), now.Month(), now.Day(), hour, 0, 0, 0, now.Location())
	}
	s.OpenNow = p.Open(now) && !now.Before(today(p.Opens)) && now.Before(today(p.Closes))
	if s.OpenNow {
		s.Closes = today(p.Closes)
	} else {
		s.Opens = nextOpening(p, now)
	}
	day := p.Closes - p.Opens
	for _, x := range []struct {
		label string
		hours int
	}{{"Urgent", p.Urgent}, {"High", p.High}, {"Normal", p.Normal}, {"Low", p.Low}} {
		s.Promises = append(s.Promises, Promised{Priority: x.label, Within: Promise(x.hours, day)})
	}

	conn, err := database.ManagerFrom(ctx).Connection()
	if err != nil {
		return Status{}, err
	}
	weekAgo := now.AddDate(0, 0, -7)
	if s.FirstAnswer, err = firstAnswer(ctx, conn, weekAgo); err != nil {
		return Status{}, err
	}
	if s.SolvedWeek, err = strata.Query[*models.Ticket](ctx).Where(models.TicketColSolvedAt, ">=", weekAgo).Count(ctx); err != nil {
		return Status{}, err
	}
	holidays, err := strata.Query[*models.Holiday](ctx).Where(models.HolidayColDate, ">=", now.Format(time.DateOnly)).
		OrderBy(models.HolidayColDate).Limit(3).Get(ctx)
	if err != nil {
		return Status{}, err
	}
	for _, h := range holidays {
		s.Holidays = append(s.Holidays, Closed{Date: h.Date.Format(time.DateOnly), Name: h.Name})
	}
	return s, nil
}

// nextOpening is when the shop opens next after now.
func nextOpening(p deadline.Policy, now time.Time) time.Time {
	for i := range 366 {
		d := now.AddDate(0, 0, i)
		opens := time.Date(d.Year(), d.Month(), d.Day(), p.Opens, 0, 0, 0, now.Location())
		if p.Open(opens) && opens.After(now) {
			return opens
		}
	}
	return time.Time{}
}

// Promise says working hours the way a customer reads them: "2 hours",
// "1 working day", "3 working days", or "12 working hours". A working day
// is day hours long.
func Promise(hours, day int) string {
	switch {
	case hours == 1:
		return "1 hour"
	case hours < day || day <= 0:
		return fmt.Sprintf("%d hours", hours)
	case hours == day:
		return "1 working day"
	case hours%day == 0:
		return fmt.Sprintf("%d working days", hours/day)
	default:
		return fmt.Sprintf("%d working hours", hours)
	}
}
