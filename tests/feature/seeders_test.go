package feature

import (
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/factory"
	"github.com/samehelhawary/golara-framework/support/chrono"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/database/factories"
)

func TestTheBusyWeek(t *testing.T) {
	factory.SeedT(t) // the same fake data again with GOLARA_FAKER_SEED, if this fails
	app := newApp(t, gtest.RefreshDatabase())
	app.Seed("DatabaseSeeder")

	// The four weeks before it (episode 63): solved tickets, two replies each.
	// The busy week's tickets are at most 3 days old; the history's newest
	// is from 4 days ago, before 21:00. Midnight 3 days ago is between them.
	ctx := app.Context()
	before := chrono.Now(ctx).Truncate(24*time.Hour).AddDate(0, 0, -3)
	history, err := strata.Query[*models.Ticket](ctx).Where(models.TicketColCreatedAt, "<", before).Count(ctx)
	if err != nil || history < 4*7*8 {
		t.Fatalf("%d tickets of history, %v", history, err)
	}

	// And Harbour Cycles, the second shop (episode 69): 40 tickets of 30
	// customers, three messages each. The history counted above is
	// Northlight's: the test's context works for Northlight.
	app.AssertDatabaseCount("tickets", 306+int(history)+40).
		AssertDatabaseCount("customers", 125+30).
		AssertDatabaseCount("replies", 903+2*int(history)+120).
		AssertDatabaseCount("tags", len(factories.TagWords))

	// The mistake of this episode: For(...) gave all 300 tickets one customer.
	tickets, err := strata.Query[*models.Ticket](ctx).With(models.TicketRel.Replies).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[int64]bool{}
	for _, ticket := range tickets {
		owners[ticket.CustomerID] = true
		for _, reply := range ticket.Replies {
			if reply.CreatedAt.Before(ticket.CreatedAt) {
				t.Fatalf("ticket %d: a reply is older than the ticket", ticket.ID)
			}
		}
	}
	if len(owners) < 50 {
		t.Fatalf("the tickets belong to %d customers, want them spread out", len(owners))
	}
}

func TestTheTicketFactoryStates(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	ctx := app.Context()
	ada, err := factories.CustomerFactory.CreateOne(ctx)
	if err != nil {
		t.Fatal(err)
	}
	of := func(t *models.Ticket) { t.CustomerID = ada.ID }

	late, err := factories.TicketFactory.State("late").CreateOne(ctx, of)
	if err != nil {
		t.Fatal(err)
	}
	solved, err := factories.TicketFactory.State("solved").CreateOne(ctx, of)
	if err != nil {
		t.Fatal(err)
	}
	if !late.Late() {
		t.Errorf("the late state made a ticket due at %v, after now", late.DueAt)
	}
	if solved.Status != "solved" || solved.SolvedAt == nil || solved.Late() {
		t.Errorf("the solved state made %q, solved at %v", solved.Status, solved.SolvedAt)
	}
}
