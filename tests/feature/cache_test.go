package feature

import (
	"testing"

	"github.com/samehelhawary/golara-framework/cache"
	"github.com/samehelhawary/golara-framework/support/chrono"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	"helpdesk/app/enums"
	"helpdesk/app/help"
	"helpdesk/app/models"
	"helpdesk/bootstrap"
)

// The help centre reads its articles from resources/help: the list on the
// home page, and each article in full.
func TestTheHelpCentre(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App)

	app.Get("/").AssertOk().AssertSeeInOrder("Finding the right frame size", "My parcel is damaged", "Returning a bike or a part")
	app.Get("/help/returns").AssertOk().
		AssertSee("Returning a bike or a part").
		AssertSeeHTML("<li>bikes with fewer than 50 km on them, and no marks from riding,</li>").
		AssertSee("made in")
	app.Get("/help/frame-size").AssertOk().AssertSeeHTML("<th>Inside leg</th>")
	app.Get("/help/no-such-article").AssertNotFound()
	app.Get("/help/..%2F..%2F.env").AssertNotFound()
}

// An article is read and rendered once, then comes from the cache until
// the help tag is flushed.
func TestArticlesAreRemembered(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App)
	ctx := app.Context()
	app.Get("/help/returns").AssertOk()

	tagged, err := app.Cache().Repository()
	if err != nil {
		t.Fatal(err)
	}
	if tagged, err = tagged.Tags(help.Tag); err != nil {
		t.Fatal(err)
	}
	cached, found, err := cache.Get[help.Article](ctx, tagged, "help:article:returns")
	if err != nil || !found || cached.Title != "Returning a bike or a part" {
		t.Fatalf("cached %+v, found %v, %v", cached, found, err)
	}

	if err := help.Forget(ctx); err != nil {
		t.Fatal(err)
	}
	if _, found, _ := cache.Get[help.Article](ctx, tagged, "help:article:returns"); found {
		t.Error("the article is still cached after Forget")
	}
}

// The desk's numbers come from the cache, and a new ticket forgets them:
// the next page counts again.
func TestTheNumbersStayRight(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeMail(app)
	app.Seed("StorySeeder")
	signIn(t, app)
	before, err := desk.CountNumbers(app.Context(), chrono.Now(app.Context()))
	if err != nil {
		t.Fatal(err)
	}
	app.Get("/tickets").AssertOk().AssertSeeHTML("<dt>Open</dt><dd x-text=\"n.open\">" + itoa(before.Open) + "</dd>")
	counts, _ := models.TicketCounts(app.Context())
	if _, found, _ := cache.Get[desk.Numbers](app.Context(), counts, "desk:numbers"); !found {
		t.Fatal("the numbers were not cached")
	}

	if _, err := desk.OpenTicket(app.Context(), desk.NewTicket{Email: "ada.lovelace@example.com", Subject: "Bent wheel", Message: "Help", Priority: enums.PriorityNormal}); err != nil {
		t.Fatal(err)
	}

	app.Get("/tickets").AssertOk().AssertSeeHTML("<dt>Open</dt><dd x-text=\"n.open\">" + itoa(before.Open+1) + "</dd>")
}
