package factories

import (
	"time"

	"github.com/samehelhawary/golara-framework/database/strata/factory"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/enums"
	"helpdesk/app/models"
	"helpdesk/app/tenant"
)

// subjects are what the busy week is about; none is a subject of the
// story seeder, so tests can still find those tickets by subject.
var subjects = []string{
	"Brakes squeak after two rides", "Where is my order?", "Wrong size delivered",
	"Can I return a helmet I wore once?", "Gears skip on the hills", "Battery of my e-bike lasts 10 km",
	"Invoice for my company", "Chain fell off on the first ride", "Bell missing from the box",
	"Can you service a bike I bought elsewhere?", "Pedal thread stripped", "Tyre pressure for gravel?",
	"Order arrived without the receipt", "Kickstand rattles", "Do you ship to Norway?",
}

// TicketFactory makes an open ticket of the last few days. Its customer
// comes from For(...) or Recycle(...), as Laravel's factories do.
var TicketFactory = factory.New(func(f *factory.F) *models.Ticket {
	now := chrono.Now(f.Context())
	created := now.Add(-time.Duration(f.IntRange(10, 60*24*3)) * time.Minute)
	t := &models.Ticket{
		ShopID:   shopOf(f),
		Subject:  f.RandomString(subjects),
		Priority: pick(f, enums.PriorityLow, enums.PriorityNormal, enums.PriorityNormal, enums.PriorityNormal, enums.PriorityHigh, enums.PriorityUrgent),
		Status:   pick(f, enums.StatusNew, enums.StatusOpen, enums.StatusOpen, enums.StatusWaiting),
		DueAt:    now.Add(time.Duration(f.IntRange(20, 60*24*2)) * time.Minute),
	}
	t.CreatedAt = created // a set time is kept; an empty one becomes now
	return t
}).
	Define("late", func(f *factory.F, t *models.Ticket) {
		t.DueAt = chrono.Now(f.Context()).Add(-time.Duration(f.IntRange(5, 240)) * time.Minute)
	}).
	Define("solved", func(f *factory.F, t *models.Ticket) {
		solved := t.CreatedAt.Add(time.Duration(f.IntRange(30, 600)) * time.Minute)
		t.Status, t.SolvedAt, t.DueAt = enums.StatusSolved, &solved, solved.Add(time.Hour)
	})

// pick is one of the values, at random; repeat a value to make it likelier.
func pick[T any](f *factory.F, values ...T) T { return values[f.IntN(len(values))] }

// shopOf is the shop of the factory's context (episode 69), Northlight
// without one: seeders and tests make Northlight's rows unless they say.
func shopOf(f *factory.F) int64 {
	if id, ok := tenant.ShopID(f.Context()); ok {
		return id
	}
	return tenant.Northlight
}
