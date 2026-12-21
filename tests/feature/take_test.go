package feature

import (
	"sync"
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"
	gevents "github.com/samehelhawary/golara-framework/events"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	"helpdesk/app/enums"
	"helpdesk/app/events"
	"helpdesk/app/models"
	"helpdesk/bootstrap"
	"helpdesk/database/factories"
)

// newcomer opens a ticket nobody has yet.
func newcomer(t *testing.T, app *gtest.App) *models.Ticket {
	t.Helper()
	ticket, err := desk.OpenTicket(app.Context(), desk.NewTicket{Email: "ada.lovelace@example.com", Subject: "Bent wheel", Message: "Help", Priority: enums.PriorityNormal})
	if err != nil {
		t.Fatal(err)
	}
	return ticket
}

// Twenty agents take the same ticket at the same moment: one wins, the
// others are told who did, and the take is announced once.
func TestOnlyOneAgentTakesATicket(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeMail(app)
	fake := gtest.FakeEvents(app, gevents.FakeOnly(gevents.Type[events.TicketTaken]()))
	ctx := app.Context()
	agents, err := factories.UserFactory.Count(20).Create(ctx, "agent")
	if err != nil {
		t.Fatal(err)
	}
	ticket := newcomer(t, app)

	var (
		start   = make(chan struct{})
		done    sync.WaitGroup
		mu      sync.Mutex
		winners []string
		holders = map[string]int{}
	)
	for _, agent := range agents {
		done.Add(1)
		go func() {
			defer done.Done()
			<-start
			won, holder, err := desk.Take(ctx, ticket.ID, agent)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				t.Error(err)
			}
			if won {
				winners = append(winners, agent.Name)
			}
			holders[holder]++
		}()
	}
	close(start) // all twenty at once
	done.Wait()

	if len(winners) != 1 {
		t.Fatalf("%d agents won: %v", len(winners), winners)
	}
	if holders[winners[0]] != 20 {
		t.Errorf("every agent should hear %q has it: %v", winners[0], holders)
	}
	gevents.AssertDispatchedOnce[events.TicketTaken](t, fake)
	gevents.AssertListening[events.TicketTaken](t, fake, "listeners.AnnounceTake")

	lines, err := strata.Query[*models.TicketEvent](ctx).Where(models.TicketEventColTicketID, ticket.ID).Where(models.TicketEventColWhat, "agent").Count(ctx)
	if err != nil || lines != 1 {
		t.Errorf("%d agent lines in the history, %v", lines, err)
	}
}

// The button: the first agent gets the ticket, the second is told who has
// it, and the button is gone.
func TestTakeThisTicket(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeMail(app)
	gtest.FakeEvents(app, gevents.FakeOnly(gevents.Type[events.TicketTaken]()))
	ticket := newcomer(t, app)
	page := "/tickets/" + itoa(ticket.ID)

	first := signIn(t, app)
	app.Get(page).AssertOk().AssertSee("Take this ticket")
	app.Post(page+"/take", nil).AssertRedirect(page)
	app.Get(page).AssertOk().AssertSee("It's yours.").AssertDontSee("Take this ticket")

	signIn(t, app)
	app.Post(page+"/take", nil).AssertRedirect(page)
	app.Get(page).AssertOk().AssertSee(first.Name + " took it first.")
}
