package feature

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/ctxdata"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/mail"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/enums"
	appmail "helpdesk/app/mail"
	"helpdesk/app/models"
	"helpdesk/app/tenant"
	"helpdesk/database/factories"
	"helpdesk/database/seeders"
)

const harbour = "http://harbour.localhost"

// Each shop's agents see their own shop's tickets, at their own address,
// and nothing of the other's (episode 69).
func TestEachShopSeesItsOwnTickets(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	app.Seed("HarbourSeeder")
	hedy, found, err := strata.Query[*models.User](app.Context()).Where(models.UserColEmail, "hedy.lamarr@harbour.test").First(app.Context())
	if err != nil || !found {
		t.Fatalf("no Hedy: %v", err)
	}
	// The top of Harbour's list: an open ticket, due first. (The seeded
	// tickets are random: the first one may be solved, and not on the list.)
	harbourCtx := tenant.With(app.Context(), seeders.Harbour)
	theirs, _, err := strata.Query[*models.Ticket](harbourCtx).Where(models.TicketColStatus, "<>", enums.StatusSolved).
		OrderBy(models.TicketColDueAt).First(harbourCtx)
	if err != nil || theirs == nil {
		t.Fatalf("no Harbour ticket: %v", err)
	}
	ours := ticketURL(t, app, "Front wheel arrived bent")

	app.ActingAs(hedy)
	app.Get(harbour + "/tickets").AssertOk().AssertSee(theirs.Subject).AssertDontSee("Front wheel arrived bent")
	app.Get(fmt.Sprintf("%s/tickets/%d", harbour, theirs.ID)).AssertOk()
	app.Get(harbour + ours).AssertNotFound()

	// Northlight's address is not Hedy's shop: her account works for Harbour.
	app.Get("/tickets").AssertForbidden()

	// And a Northlight agent can't open Harbour's ticket at Northlight.
	grace, err := factories.UserFactory.CreateOne(app.Context(), "agent")
	if err != nil {
		t.Fatal(err)
	}
	app.ActingAs(grace)
	app.Get(fmt.Sprintf("/tickets/%d", theirs.ID)).AssertNotFound()
}

// A ticket sent at Harbour's address belongs to Harbour, and the queued
// mail to its customer still knows the shop: the job gets the request's
// context (Golara v1.7.26).
func TestATicketGoesToTheShopOfItsAddress(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	mails := gtest.FakeMail(app)
	app.Seed("StorySeeder")

	app.Post(harbour+"/tickets", newTicket()).AssertSessionHasNoErrors()

	ticket, found, err := strata.Query[*models.Ticket](app.Context()).WithoutGlobalScopes("shop").OrderByDesc(models.TicketColID).First(app.Context())
	if err != nil || !found || ticket.ShopID != seeders.Harbour {
		t.Fatalf("the new ticket: %+v, %v", ticket, err)
	}
	// The listener finds the ticket in its queued job only with the shop:
	// without it, the scope finds nothing, and no mail goes.
	mail.AssertSent(t, mails, func(m appmail.TicketReceived, sent *mail.Mail) bool {
		return m.Number == ticket.ID && sent.HasTo("ada.lovelace@example.com")
	})
}

// Without a shop in the context, as in a command, the scope finds no
// ticket and a new one is refused: nothing of either shop leaks.
func TestWithoutAShopNothingIsFound(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	ctx := ctxdata.Forget(app.Context(), "shop_id")

	if n, err := strata.Query[*models.Ticket](ctx).Count(ctx); err != nil || n != 0 {
		t.Fatalf("without a shop: %d tickets, %v", n, err)
	}
	customer, err := factories.CustomerFactory.CreateOne(app.Context())
	if err != nil {
		t.Fatal(err)
	}
	err = strata.Save(ctx, &models.Ticket{CustomerID: customer.ID, Subject: "Orphan", DueAt: time.Now()})
	if !errors.Is(err, tenant.ErrNoShop) {
		t.Fatalf("saved without a shop: %v", err)
	}
}

// reports:days counts each shop's days into the reporting database, and
// the dashboard's chart reads them from there.
func TestReportsGoToTheSecondDatabase(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	app.Seed("HarbourSeeder")
	now := app.FreezeTime()
	yesterday := now.AddDate(0, 0, -1).Format(time.DateOnly)
	count := func(shop int64) int64 {
		ctx := tenant.With(app.Context(), shop)
		n, err := strata.Query[*models.Ticket](ctx).WhereBetween(models.TicketColCreatedAt, []any{
			now.AddDate(0, 0, -1).Truncate(24 * time.Hour), now.Truncate(24 * time.Hour)}).Count(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}

	app.Command("reports:days", "--days=3").ExpectsOutputToContain("Harbour Cycles").AssertExitCode(0)

	app.AssertDatabaseCount("day_reports", 6, "reporting").
		AssertDatabaseHas("day_reports", map[string]any{"shop_id": seeders.Harbour, "day": yesterday, "opened": count(seeders.Harbour)}, "reporting").
		AssertDatabaseHas("day_reports", map[string]any{"shop_id": tenant.Northlight, "day": yesterday, "opened": count(tenant.Northlight)}, "reporting")
}
