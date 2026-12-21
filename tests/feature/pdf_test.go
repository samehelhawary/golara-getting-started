package feature

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/process"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	"helpdesk/app/models"
	"helpdesk/app/pdf"
	"helpdesk/bootstrap"
)

// weasyprint is a fake weasyprint: a "PDF" made of the HTML's title.
var weasyprint = process.FakeMap{
	"weasyprint *": func(s process.Spec) any {
		title := s.Input[strings.Index(s.Input, "<title>")+7 : strings.Index(s.Input, "</title>")]
		return process.FakeResult{Output: "%PDF-1.7 " + title}
	},
}

// An agent prints a ticket: weasyprint gets the print view on its input,
// the browser gets the PDF, and the history says who printed it, after the
// response.
func TestAnAgentPrintsATicket(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	procs := gtest.FakeProcesses(app, weasyprint).PreventStrayProcesses()
	app.Seed("StorySeeder")
	ticket, agent := bentWheel(t, app)
	app.ActingAs(agent)

	app.Get(fmt.Sprintf("/tickets/%d/pdf", ticket.ID)).
		AssertOk().
		AssertHeader("Content-Type", "application/pdf").
		AssertHeader("Content-Disposition", fmt.Sprintf(`inline; filename="ticket-%d.pdf"`, ticket.ID)).
		AssertSeeText(fmt.Sprintf("%%PDF-1.7 Ticket %d: Front wheel arrived bent", ticket.ID))

	procs.AssertRanTimes(t, func(s process.Spec) bool {
		return s.Line == "weasyprint --quiet - -" && s.Timeout == pdf.Timeout && strings.Contains(s.Input, "Front wheel arrived bent")
	}, 1)
	if err := app.WaitDeferred(context.Background()); err != nil {
		t.Fatal(err)
	}
	app.AssertDatabaseHas("ticket_events", map[string]any{"ticket_id": ticket.ID, "what": "pdf", "user_id": agent.ID})
}

// When weasyprint fails, the agent gets an error page, and nothing goes
// into the history.
func TestAFailedPrint(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeProcesses(app, process.FakeMap{"weasyprint *": process.FakeResult{ErrorOutput: "CSS parse error", ExitCode: 1}})
	app.Seed("StorySeeder")
	ticket, agent := bentWheel(t, app)
	app.ActingAs(agent)

	app.Get(fmt.Sprintf("/tickets/%d/pdf", ticket.ID)).AssertStatus(500)
	if err := app.WaitDeferred(context.Background()); err != nil {
		t.Fatal(err)
	}
	app.AssertDatabaseMissing("ticket_events", map[string]any{"ticket_id": ticket.ID, "what": "pdf"})
}

// The print view shows the ticket and the whole conversation, the team's
// messages under the agent's name.
func TestThePrintView(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	ticket, agent := bentWheel(t, app)
	if err := strata.Save(app.Context(), &models.Reply{TicketID: ticket.ID, UserID: &agent.ID, Body: "A new wheel is on its way."}); err != nil {
		t.Fatal(err)
	}

	html, err := pdf.HTML(app.Context(), ticket)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Ticket " + fmt.Sprint(ticket.ID) + ": Front wheel arrived bent", "ada.lovelace@example.com", agent.Name + ", Northlight Bikes", "A new wheel is on its way.", "@page"} {
		if !strings.Contains(html, want) {
			t.Errorf("the print view has no %q", want)
		}
	}
}

// tickets:pdf prints several tickets at once, onto the local disk.
func TestPrintSeveralTickets(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	procs := gtest.FakeProcesses(app, weasyprint).PreventStrayProcesses()
	disk := gtest.FakeStorage(app, "local")
	app.Seed("StorySeeder")

	app.Command("tickets:pdf", "1", "2", "3", "--limit=2").
		ExpectsOutputToContain("Printed 3 tickets in").
		ExpectsOutputToContain("2 at a time.").
		AssertExitCode(0)
	procs.AssertRanTimes(t, "weasyprint --quiet - -", 3)
	for _, n := range []string{"1", "2", "3"} {
		disk.AssertExists(t, "pdfs/ticket-"+n+".pdf")
	}

	app.Command("tickets:pdf", "999").ExpectsOutputToContain("there is no ticket 999").AssertExitCode(1)
}

// fakePrinter is a Printer without weasyprint: its "PDF" is the subject.
type fakePrinter struct{}

func (fakePrinter) Ticket(ctx context.Context, ticket *models.Ticket) ([]byte, error) {
	return []byte("%PDF-fake " + ticket.Subject), nil
}

// The printer is a service (episode 66): a test swaps it for a fake in one
// line, and the route uses the fake. Swap names the type the container
// resolves, pdf.Printer: Swap(fakePrinter{}) alone binds a fakePrinter,
// which nothing asks for, and weasyprint runs.
func TestThePrinterIsAService(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), gtest.Swap[pdf.Printer](fakePrinter{}))
	app.Seed("StorySeeder")
	ticket, agent := bentWheel(t, app)
	app.ActingAs(agent)

	app.Get(fmt.Sprintf("/tickets/%d/pdf", ticket.ID)).AssertOk().AssertSeeText("%PDF-fake Front wheel arrived bent")
}

// The rules, the directory and the printer are singletons: the container
// builds each once, when the app starts.
func TestTheDeskServicesAreSingletons(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.Config("services.directory.url", "http://directory.test"))
	if gtest.Make[*desk.Rulebook](app) != gtest.Make[*desk.Rulebook](app) {
		t.Error("two Rulebooks")
	}
	if d := gtest.Make[*desk.Directory](app); d.BaseURL != "http://directory.test" || d.Timeout != 2*time.Second {
		t.Errorf("the directory is %+v", d)
	}
	if _, ok := gtest.Make[pdf.Printer](app).(*pdf.Weasyprint); !ok {
		t.Error("the printer isn't weasyprint")
	}
}
