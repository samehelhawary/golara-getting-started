package feature

import (
	"bytes"
	"encoding/csv"
	"testing"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

func TestTheExportIsComplete(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App)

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
	app := gtest.NewApp(t, bootstrap.App)

	app.Get("/tickets/1048").AssertOk().AssertSee("Front wheel arrived bent")
	app.GetJSON("/tickets/1048").AssertOk().AssertJSONPath("customer", "Ada Lovelace")
	app.Get("/tickets/7").AssertNotFound().AssertSee("There is no ticket 7")
}
