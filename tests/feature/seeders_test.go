package feature

import (
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/factory"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
	"helpdesk/database/factories"
)

func TestTheBusyWeek(t *testing.T) {
	factory.SeedT(t) // the same fake data again with GOLARA_FAKER_SEED, if this fails
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("DatabaseSeeder")

	app.AssertDatabaseCount("tickets", 306).
		AssertDatabaseCount("customers", 125).
		AssertDatabaseCount("replies", 903).
		AssertDatabaseCount("tags", len(factories.TagWords))

	// The mistake of this episode: For(...) gave all 300 tickets one customer.
	ctx := app.Context()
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
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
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
