package feature

import (
	"bytes"
	"encoding/csv"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/http/middleware"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

func TestTheExportIsComplete(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase()) // for the signed-in user
	signIn(t, app)
	app.Get("/tickets/export").AssertRedirect("/confirm-password")
	// As if the password was typed a moment ago.
	app.WithSession(map[string]any{middleware.PasswordConfirmedKey: time.Now().Unix()})

	res := app.Get("/tickets/export?rows=5000").
		AssertOk().
		AssertHeader("Content-Disposition", "attachment; filename=tickets.csv")

	rows, err := csv.NewReader(bytes.NewReader(res.Body())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5001 {
		t.Fatalf("got %d lines, want the header and 5000 tickets", len(rows))
	}
	if last := rows[5000][0]; last != "5000" {
		t.Errorf("the last ticket is %s, want 5000", last)
	}
}

func TestATicketAsPageAndAsJSON(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)

	app.Seed("StorySeeder")
	app.Get(ticketURL(t, app, "Front wheel arrived bent")).AssertOk().AssertSee("Front wheel arrived bent")
	app.GetJSON(ticketURL(t, app, "Front wheel arrived bent")).AssertOk().AssertJSONPath("customer.name", "Ada Lovelace")
	app.Get("/tickets/7").AssertNotFound().AssertSee("Nothing hangs here")
}
