package feature

import (
	"fmt"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	"helpdesk/app/models"
	"helpdesk/app/tenant"
	"helpdesk/database/seeders"
)

func saveReply(t *testing.T, app *gtest.App, name, body string) {
	t.Helper()
	if err := strata.Save(app.Context(), &models.SavedReply{Name: name, Body: body}); err != nil {
		t.Fatal(err)
	}
}

// A saved reply is rendered for the ticket: the customer's name and the
// ticket's number, as plain text, O'Brien and all (episode 70).
func TestASavedReplyFillsInTheTicket(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	ticket, agent := bentWheel(t, app)
	saveReply(t, app, "Photos, please", "Hello {{ customer.first_name }}, photos of ticket {{ ticket.number }}, please. {{ agent.first_name }}")

	app.ActingAs(agent)
	app.Get(fmt.Sprintf("/tickets/%d", ticket.ID)).AssertOk().
		AssertSee("Saved replies", "Photos, please", fmt.Sprintf("Hello Ada, photos of ticket %d, please.", ticket.ID))

	ticket.Customer = &models.Customer{Name: "Niamh O'Brien"}
	text, err := desk.RenderReply(app.Context(), &models.SavedReply{Name: "x", Body: "Dear {{ customer.name }}"}, desk.ReplyData(app.Context(), ticket, agent))
	if err != nil || text != "Dear Niamh O'Brien" {
		t.Errorf("rendered %q, %v", text, err)
	}
}

// A reply with a mistake where the sample doesn't go (only on late
// tickets) is saved, and on a late ticket it shows a message: the page
// and the other replies still work.
func TestATemplateWithAMistakeGivesAMessage(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	ticket, agent := bentWheel(t, app)
	ticket.DueAt = time.Now().Add(-time.Hour)
	if err := strata.Save(app.Context(), ticket); err != nil {
		t.Fatal(err)
	}
	saveReply(t, app, "Sorry for the wait", "Hello,\n@if(ticket.late)\nIt is {{ late_by }} late.\n@endif\n")
	saveReply(t, app, "Photos, please", "Photos, please.")

	app.ActingAs(agent)
	app.Get(fmt.Sprintf("/tickets/%d", ticket.ID)).AssertOk().
		AssertSee("This saved reply has a mistake", "Line 3, column 10: undefined variable late_by", "Photos, please.")
}

// Managers save only templates that work on the sample ticket; the
// preview says what is wrong, line and column, and never fails.
func TestManagersSaveOnlyWorkingTemplates(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	signInAdmin(t, app)

	app.PostJSON("/manager/replies/preview", map[string]any{"body": "Ticket {{ ticket.number + }}"}).AssertOk().
		AssertJSONPath("error", "Line 1, column 26: unexpected end of expression")
	app.PostJSON("/manager/replies/preview", map[string]any{"body": "Hello {{ customer.first_name }}, ticket {{ ticket.number }}"}).AssertOk().
		AssertJSONPath("text", "Hello Ada, ticket 1048")

	app.Post("/manager/replies", map[string]any{"name": "Broken", "body": "Ticket {{ ticket.number + }}"}).
		AssertSessionHasErrors(map[string]any{"body": "Line 1, column 26: unexpected end of expression"})
	app.Post("/manager/replies", map[string]any{"name": "Works", "body": "Ticket {{ ticket.number }}"}).AssertRedirect("/manager/replies")
	app.AssertDatabaseHas("saved_replies", map[string]any{"name": "Works", "shop_id": tenant.Northlight}).
		AssertDatabaseMissing("saved_replies", map[string]any{"name": "Broken"})
}

// Each shop has its own saved replies.
func TestEachShopHasItsOwnReplies(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	app.Seed("SavedRepliesSeeder")
	saveReply(t, app, "Only Northlight's", "Hi")

	harbour := tenant.With(app.Context(), seeders.Harbour)
	n, err := strata.Query[*models.SavedReply](harbour).Count(harbour)
	if err != nil || n != 3 {
		t.Errorf("Harbour has %d saved replies, %v; want its 3", n, err)
	}
}
