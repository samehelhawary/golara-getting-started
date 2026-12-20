package feature

import (
	"testing"
	"time"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	"helpdesk/bootstrap"
)

func TestTheNumbersOfTheDesk(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	ctx := app.Context()
	now := time.Now()

	in := func(d time.Duration) desk.NewTicket {
		return desk.NewTicket{Email: "ada@example.com", Subject: "Bent wheel", Priority: "urgent", Due: now.Add(d)}
	}
	for _, d := range []time.Duration{-time.Hour, -time.Minute, time.Hour} { // two late, one not
		if _, err := desk.OpenTicket(ctx, in(d)); err != nil {
			t.Fatal(err)
		}
	}
	app.AssertDatabaseCount("customers", 1) // one customer, three tickets

	got, err := desk.CountNumbers(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if want := (desk.Numbers{Open: 3, Late: 2}); got != want {
		t.Errorf("numbers = %+v, want %+v", got, want)
	}
	app.Get("/tickets").AssertOk().AssertSeeInOrder("Open", "3", "Late", "2", "Solved today", "0")
}

func TestATicketAndItsCustomerAreSavedTogether(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	ctx := app.Context()
	conn, err := app.DB().Connection()
	if err != nil {
		t.Fatal(err)
	}
	ticket := desk.NewTicket{Email: "new@example.com", Subject: "Lost", Priority: "low", Due: time.Now()}

	// Break the second step on purpose: there is no tickets table.
	// (RefreshDatabase undoes this when the test ends.)
	if err := conn.Statement(ctx, "alter table tickets rename to tickets_away"); err != nil {
		t.Fatal(err)
	}
	if _, err := desk.OpenTicket(ctx, ticket); err == nil {
		t.Fatal("the ticket was saved without a tickets table")
	}
	// The customer of the first step was rolled back with it.
	app.AssertDatabaseMissing("customers", map[string]any{"email": "new@example.com"})

	if err := conn.Statement(ctx, "alter table tickets_away rename to tickets"); err != nil {
		t.Fatal(err)
	}
	if number, err := desk.OpenTicket(ctx, ticket); err != nil || number < 1 {
		t.Fatalf("number %d, err %v", number, err)
	}
	app.AssertDatabaseHas("customers", map[string]any{"email": "new@example.com"})
}
