package feature

import (
	"testing"

	"github.com/samehelhawary/golara-framework/contrib/social"
	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/bootstrap"
)

// signInWith runs the sign-in with a faked account: the redirect to the
// service, which sends the user straight back to the callback.
func signInWith(t *testing.T, app *gtest.App, account *social.User) *gtest.Response {
	t.Helper()
	social.Fake(t, account)
	callback := app.Get("/auth/" + account.Provider + "/redirect").AssertRedirect().Header().Get("Location")
	return app.Get(callback)
}

// Grace signs in with the company account: the same user, now linked.
func TestTheCompanyAccountSignsInAnAgent(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	ctx := app.Context()
	grace, err := strata.Query[*models.User](ctx).Where(models.UserColName, "Grace Hopper").FirstOrFail(ctx)
	if err != nil {
		t.Fatal(err)
	}

	signInWith(t, app, &social.User{Provider: "oidc", ID: "grace.hopper", Name: "Grace Hopper",
		Email: "grace.hopper@northlight.test", EmailVerified: true}).AssertRedirect("/dashboard")
	app.AssertAuthenticatedAs(grace)
	app.AssertDatabaseHas("social_accounts", map[string]any{"user_id": grace.ID, "provider": "oidc", "provider_user_id": "grace.hopper"})
	app.Get("/tickets").AssertOk()
}

// A new colleague joins the desk at their first sign-in.
func TestANewColleagueBecomesAnAgent(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	signInWith(t, app, &social.User{Provider: "oidc", ID: "annie.easley", Name: "Annie Easley",
		Email: "annie.easley@northlight.test", EmailVerified: true}).AssertRedirect("/dashboard")
	app.AssertAuthenticated()
	app.AssertDatabaseHas("users", map[string]any{"email": "annie.easley@northlight.test", "role": "agent"})
	app.Get("/tickets").AssertOk()
}

// The company sign-in can't take over a customer account whose address it
// did not verify.
func TestAnUnverifiedAddressIsRefused(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	user := customerAccount(t, app, "ada.lovelace@example.com")

	signInWith(t, app, &social.User{Provider: "oidc", ID: "x", Email: user.Email}).AssertRedirect("/login")
	app.AssertGuest()
}
