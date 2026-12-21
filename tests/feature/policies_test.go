package feature

import (
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
	"helpdesk/database/factories"
)

// customerAccount gives the seeded customer with this address an account,
// as confirming the address does (episode 32).
func customerAccount(t *testing.T, app *gtest.App, email string) *models.User {
	t.Helper()
	ctx := app.Context()
	user, err := factories.UserFactory.CreateOne(ctx, map[string]any{"email": email})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := strata.Query[*models.Customer](ctx).Where(models.CustomerColEmail, email).
		Update(ctx, map[string]any{models.CustomerColUserID: user.ID}); err != nil {
		t.Fatal(err)
	}
	return user
}

// A customer reads their own tickets, and nobody else's.
func TestCustomersSeeOnlyTheirOwnTickets(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	own := ticketURL(t, app, "Front wheel arrived bent")
	other := ticketURL(t, app, "Brakes don't hold after the repair")

	app.ActingAs(customerAccount(t, app, "ada.lovelace@example.com"))
	app.Get(own).AssertOk().
		AssertSeeText("Front wheel arrived bent", "The money, please.").
		AssertDontSee("Notes for the team", "History", "Move to bin")
	app.Get(other).AssertForbidden()
	app.Patch(own+"/status", map[string]any{"status": "solved", "agent_id": ""}).AssertForbidden()
	app.Delete(own, nil).AssertForbidden()
}

// The team sees every ticket, and only the team can take one.
func TestTheTeamSeesEveryTicket(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	customerAccount(t, app, "ada.lovelace@example.com")
	signIn(t, app)

	app.Get(ticketURL(t, app, "Brakes don't hold after the repair")).AssertOk().
		AssertSee("Notes for the team", "Move to bin")
	app.Get(ticketURL(t, app, "Front wheel arrived bent")).AssertOk().
		AssertDontSee(`<option value="4">`) // Ada's account is not in the agent list
}

// Only admins run the team.
func TestTheTeamGate(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	ctx := app.Context()
	person := func(name string) *models.User {
		u, err := strata.Query[*models.User](ctx).Where(models.UserColName, name).FirstOrFail(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	g := app.App.Gate()
	if g.ForUser(person("Grace Hopper")).Allows(ctx, "manage-team") {
		t.Error("an agent may manage the team")
	}
	if !g.ForUser(person("Margaret Hamilton")).Allows(ctx, "manage-team") {
		t.Error("the admin may not manage the team")
	}
	app.ActingAs(person("Grace Hopper")).Get("/tickets").AssertDontSee(">Team<")
	app.ActingAs(person("Margaret Hamilton")).Get("/tickets").AssertSee("Team")
}
