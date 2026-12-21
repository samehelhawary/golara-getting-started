package feature

import (
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
	"helpdesk/database/factories"
)

// One address, a page for each role.
func TestTheSameAddressForEachRole(t *testing.T) {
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

	// Ada, a customer with an account, sees her own ticket.
	ada, err := factories.UserFactory.CreateOne(ctx, map[string]any{"name": "Ada Lovelace", "email": "ada.lovelace@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := strata.Query[*models.Customer](ctx).Where(models.CustomerColEmail, ada.Email).
		Update(ctx, map[string]any{models.CustomerColUserID: ada.ID}); err != nil {
		t.Fatal(err)
	}
	app.ActingAs(ada).Get("/dashboard").AssertOk().
		AssertSee("Your tickets", "Front wheel arrived bent").
		AssertDontSee("Brakes") // Mary Jackson's ticket
	app.Get("/tickets").AssertForbidden()

	// Grace, an agent, sees the desk.
	app.ActingAs(person("Grace Hopper")).Get("/dashboard").AssertOk().AssertSee("Late").AssertDontSee("Your tickets")
	app.Get("/tickets").AssertOk()

	// Margaret, the admin, sees the team.
	app.ActingAs(person("Margaret Hamilton")).Get("/dashboard").AssertOk().
		AssertSeeInOrder("Team", "Alan Turing", "Agent", "Grace Hopper", "Agent", "Margaret Hamilton", "Admin")
	app.Get("/tickets").AssertOk()
}

// Nobody signs up as an admin.
func TestTheFormCantChooseARole(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Post("/register", map[string]any{
		"name": "Mallory", "email": "mallory@example.com", "role": "admin",
		"password": "a long bike ride", "password_confirmation": "a long bike ride",
	}).AssertRedirect("/verify-email")
	app.AssertDatabaseHas("users", map[string]any{"email": "mallory@example.com", "role": "customer"})
}
