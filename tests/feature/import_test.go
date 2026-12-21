package feature

import (
	"fmt"
	"strings"
	"testing"

	"github.com/samehelhawary/golara-framework/bus"
	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/jobs"
	"helpdesk/app/models"
	"helpdesk/bootstrap"
	"helpdesk/database/factories"
)

// signInAdmin signs the test in as a new admin.
func signInAdmin(t *testing.T, app *gtest.App) *models.User {
	t.Helper()
	user, err := factories.UserFactory.CreateOne(app.Context(), "admin")
	if err != nil {
		t.Fatal(err)
	}
	app.ActingAs(user)
	return user
}

// customerFile is a CSV file of n new customers, and extra lines after
// them.
func customerFile(n int, extra ...string) *gtest.File {
	var b strings.Builder
	b.WriteString("Email,Name,Phone\n") // any order, any case
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "rider%d@example.com,Rider %d,+44 20 7946 %04d\n", i, i, i)
	}
	for _, l := range extra {
		b.WriteString(l + "\n")
	}
	return gtest.FakeFile("customers.csv", []byte(b.String()), "text/csv")
}

func customerCount(t *testing.T, app *gtest.App) int64 {
	t.Helper()
	n, err := strata.Query[*models.Customer](app.Context()).Count(app.Context())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// An import saves new customers, updates those who are here, leaves out
// rows it can't use, and deletes the file when it's done. In tests the
// queue runs the jobs at once.
func TestImportingCustomers(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	files := gtest.FakeStorage(app, "local")
	signInAdmin(t, app)
	if _, err := factories.CustomerFactory.CreateOne(app.Context(), map[string]any{"name": "Ada Lovelace", "email": "ada.lovelace@example.com"}); err != nil {
		t.Fatal(err)
	}
	before := customerCount(t, app)

	file := customerFile(1200,
		"ada.lovelace@example.com,Ada Lovelace,+44 20 7946 0815", // here already
		"rider7@example.com,Rider Seven,",                        // twice in one part: the last one wins
		"not an address,Somebody,",                               // left out
		"nobody@example.com,,",                                   // no name: left out
	)
	app.Post("/customers/import", map[string]any{"file": file}).
		AssertSessionHasNoErrors().AssertRedirect("/customers/import").
		AssertSessionHas("status", "Importing 1,204 customers. Watch them come in below, or leave: the import goes on.")

	if got := customerCount(t, app) - before; got != 1200 {
		t.Errorf("%d new customers, want 1200", got)
	}
	app.AssertDatabaseHas("customers", map[string]any{"email": "ada.lovelace@example.com", "phone": "+442079460815"}).
		AssertDatabaseHas("customers", map[string]any{"email": "rider7@example.com", "name": "Rider Seven", "phone": nil}).
		AssertDatabaseMissing("customers", map[string]any{"email": "nobody@example.com"})
	files.AssertCount(t, "imports", 0)

	app.Get("/customers/import").AssertOk().AssertSee("customers.csv", "Done: 1,202 customers saved, 2 rows left out")
}

// The import is a batch of parts of 500 rows; when they have run, it
// deletes the file.
func TestAnImportIsABatchOfParts(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeStorage(app, "local")
	fake := gtest.FakeBus(app)
	signInAdmin(t, app)

	app.Post("/customers/import", map[string]any{"file": customerFile(1001)}).AssertSessionHasNoErrors()

	fake.AssertBatched(t, func(b *bus.PendingBatchFake) bool {
		parts := b.Jobs()
		last, ok := parts[len(parts)-1].(jobs.ImportCustomers)
		return b.Name() == jobs.ImportName && len(parts) == 3 && ok && last.From == 1001 && last.To == 1001 &&
			b.Options().AllowFailures && b.Callbacks("finally") == 1
	})
}

// Stopping an import skips the parts that haven't run, and deletes the
// file. The jobs wait in the database queue for a worker here.
func TestStoppingAnImport(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), gtest.Config("queue.default", "database"))
	files := gtest.FakeStorage(app, "local")
	signInAdmin(t, app)
	before := customerCount(t, app)

	app.Post("/customers/import", map[string]any{"file": customerFile(1200)}).AssertSessionHasNoErrors()
	app.Get("/customers/import").AssertSee("0 of 1,200 customers", "Stop") // there before the worker starts
	batches, err := bus.From(app.Context()).Batches(app.Context(), 1, "")
	if err != nil || len(batches) != 1 {
		t.Fatalf("batches: %v %v", batches, err)
	}
	id := batches[0].ID
	app.GetJSON("/customers/imports/" + id).AssertOk().AssertJSON(map[string]any{"rows": 1200, "saved": 0, "finished": false})

	app.Post("/customers/imports/"+id+"/stop", nil).AssertRedirect("/customers/import").
		AssertSessionHas("status", "Stopped. The customers imported so far stay.")
	app.Command("queue:work --stop-when-empty").AssertExitCode(0)

	if got := customerCount(t, app) - before; got != 0 {
		t.Errorf("%d customers imported after the stop", got)
	}
	files.AssertCount(t, "imports", 0)
	app.GetJSON("/customers/imports/" + id).AssertJSON(map[string]any{"stopped": true})
	app.Get("/customers/import").AssertSee("Stopped after 0 of 1,200 customers")
}

// Files the import can't use go back with a message; agents can't import.
func TestImportChecksTheFile(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeStorage(app, "local")
	signInAdmin(t, app)

	for file, message := range map[*gtest.File]string{
		gtest.FakeFile("people.csv", []byte("first,last\nAda,Lovelace\n")): "The first line needs the columns name and email (and phone, if you have numbers).",
		gtest.FakeFile("people.csv", []byte("name,email\n")):               "There are no customers in that file, only its first line.",
		gtest.FakeFile("people.xlsx", []byte("PK...")):                     "That isn't a CSV file. Save the sheet as CSV and try again.",
	} {
		app.Post("/customers/import", map[string]any{"file": file}).AssertSessionHasErrors(map[string]any{"file": message})
	}
	app.Post("/customers/import", map[string]any{}).AssertSessionHasErrors(map[string]any{"file": "Choose a CSV file first."})

	signIn(t, app)
	app.Get("/customers/import").AssertForbidden()
	app.Post("/customers/import", map[string]any{"file": customerFile(1)}).AssertForbidden()
}
