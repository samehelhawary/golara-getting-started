package feature

import (
	"fmt"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/contrib/apitokens"
	"github.com/samehelhawary/golara-framework/support/chrono"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	"helpdesk/bootstrap"
)

// A customer makes a token on their profile; it is shown once.
func TestACustomerMakesATokenForAProgram(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	ada := customerAccount(t, app, "ada.lovelace@example.com")
	app.ActingAs(ada)

	app.Post("/profile/tokens", map[string]any{"token_name": "", "access": "read", "expires": "90"}).
		AssertSessionHasErrors(map[string]any{"token_name": "Name the program, so you know the token later."})
	app.Post("/profile/tokens", map[string]any{"token_name": "My shop", "access": "read", "expires": "90"}).
		AssertRedirect("/profile#tokens")
	app.Get("/profile").AssertOk().
		AssertSeeText("Your new token", "My shop", "Read only", "Never used", "Works until").
		AssertSee("porter_")
	app.Get("/profile").AssertSeeText("My shop").AssertDontSeeText("Your new token") // once

	tokens, err := apitokens.TokensOf(app.Context(), ada)
	if err != nil || len(tokens) != 1 {
		t.Fatalf("tokens %v, %v", tokens, err)
	}
	if got := tokens[0].Abilities; len(got) != 1 || got[0] != desk.CanRead {
		t.Errorf("abilities %v, want only %s", got, desk.CanRead)
	}
	if left := tokens[0].ExpiresAt.Sub(chrono.Now(app.Context())); left < 89*24*time.Hour || left > 90*24*time.Hour {
		t.Errorf("expires in %s, want 90 days", left)
	}
}

// A read-only token may look, but not write.
func TestAReadOnlyTokenMayLookButNotWrite(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	ada := customerAccount(t, app, "ada.lovelace@example.com")
	nt, err := apitokens.CreateToken(app.Context(), ada, "My shop", desk.Abilities(false), apitokens.CreateOptions{})
	if err != nil {
		t.Fatal(err)
	}
	own := ticketURL(t, app, "Front wheel arrived bent")

	app.WithToken(nt.PlainText)
	app.GetJSON("/api/tickets").AssertOk().AssertJSONCount(1, "data")
	app.GetJSON("/api" + own).AssertOk()
	app.PostJSON("/api/tickets", map[string]any{"subject": "Chain snapped", "message": "The chain broke on a climb.", "priority": "high"}).
		AssertForbidden().AssertJSONPath("message", "Invalid ability provided.")
	app.PostJSON("/api"+own+"/replies", map[string]any{"message": "Any news?"}).AssertForbidden()
	app.AssertDatabaseMissing("replies", map[string]any{"body": "Any news?"})
}

// A token stops working when it expires, and when it is revoked.
func TestATokenStopsWorking(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	ada := customerAccount(t, app, "ada.lovelace@example.com")
	ctx := app.Context()
	soon, _ := apitokens.CreateToken(ctx, ada, "Trial", desk.Abilities(false), apitokens.CreateOptions{ExpiresAt: chrono.Now(ctx).Add(time.Hour)})
	shop, _ := apitokens.CreateToken(ctx, ada, "My shop", desk.Abilities(true), apitokens.CreateOptions{})

	app.WithToken(soon.PlainText).GetJSON("/api/tickets").AssertOk()
	app.Travel(61 * time.Minute)
	app.WithToken(soon.PlainText).GetJSON("/api/tickets").AssertUnauthorized()

	// Revoked on the profile: the program's next request fails.
	app.ActingAs(ada)
	app.Delete(fmt.Sprintf("/profile/tokens/%d", shop.Token.ID), nil).AssertRedirect("/profile#tokens")
	app.WithToken(shop.PlainText).GetJSON("/api/tickets").AssertUnauthorized()
}

// Nobody revokes someone else's token, even knowing its number.
func TestNobodyRevokesSomeoneElsesToken(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	ada := customerAccount(t, app, "ada.lovelace@example.com")
	mary := customerAccount(t, app, "mary.jackson@example.com")
	shop, _ := apitokens.CreateToken(app.Context(), ada, "My shop", desk.Abilities(true), apitokens.CreateOptions{})

	app.ActingAs(mary)
	app.Delete(fmt.Sprintf("/profile/tokens/%d", shop.Token.ID), nil).AssertNotFound()
	app.WithToken(shop.PlainText).GetJSON("/api/tickets").AssertOk()
}
