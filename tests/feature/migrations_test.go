package feature

import (
	"testing"

	"github.com/samehelhawary/golara-framework/database/schema"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

func TestTheTicketTables(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase()) // runs every migration
	ctx := app.Context()
	conn, err := app.DB().Connection()
	if err != nil {
		t.Fatal(err)
	}
	s := schema.For(conn)

	for table, columns := range map[string][]string{
		"customers": {"id", "name", "email", "phone"},
		"tickets":   {"id", "customer_id", "agent_id", "subject", "priority", "status", "due_at", "solved_at"},
	} {
		if ok, err := s.HasColumns(ctx, table, columns...); err != nil || !ok {
			t.Errorf("%s needs the columns %v (err %v)", table, columns, err)
		}
	}

	// A ticket needs a customer that exists.
	err = conn.Insert(ctx, "insert into tickets (customer_id, subject, due_at) values (?, ?, ?)", 999, "Lost", "2026-12-21 10:00:00")
	if err == nil {
		t.Error("a ticket for customer 999, who does not exist, was saved")
	}

	conn.Insert(ctx, "insert into customers (name, email) values (?, ?)", "Ada Lovelace", "ada@example.com")
	if err := conn.Insert(ctx, "insert into tickets (customer_id, subject, due_at) values (?, ?, ?)", 1, "Front wheel arrived bent", "2026-12-21 10:00:00"); err != nil {
		t.Fatal(err)
	}
	app.AssertDatabaseHas("tickets", map[string]any{"subject": "Front wheel arrived bent", "status": "new", "priority": "normal"})
}
