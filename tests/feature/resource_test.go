package feature

import (
	"testing"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

// One ticket, from new to solved, through the resource pages.
func TestATicketFromNewToSolved(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder")

	app.Post("/tickets", map[string]any{
		"email": "ada.lovelace@example.com", "subject": "Saddle creaks", "priority": "low",
		"message": "My saddle creaks on every turn.",
	}).AssertSessionHasNoErrors()
	ticket := ticketURL(t, app, "Saddle creaks")

	// Edit: a new subject and a higher priority, which moves the deadline.
	app.Get(ticket+"/edit").AssertOk().AssertSee("Edit ticket", "Saddle creaks")
	app.Put(ticket, map[string]any{"subject": "Saddle creaks when cornering", "priority": "high"}).
		AssertRedirect(ticket).AssertSessionHas("status", "Saved.")
	app.Get(ticket).AssertSee("Saddle creaks when cornering").
		AssertSeeText("changed the priority from Low to High")

	// Solve it: the model's Saving hook sets solved_at.
	app.Patch(ticket+"/status", map[string]any{"status": "solved", "agent_id": ""}).AssertRedirect(ticket)
	app.AssertDatabaseHas("tickets", map[string]any{"subject": "Saddle creaks when cornering", "status": "solved"}).
		AssertDatabaseMissing("tickets", map[string]any{"subject": "Saddle creaks when cornering", "solved_at": nil})
	app.Get("/tickets").AssertSeeInOrder("Solved today", "1")
	app.Get(ticket).AssertSee("Solved").AssertDontSee("Answer by")

	// Opened again, it is no longer solved.
	app.Patch(ticket+"/status", map[string]any{"status": "open", "agent_id": ""})
	app.AssertDatabaseHas("tickets", map[string]any{"subject": "Saddle creaks when cornering", "solved_at": nil})

	// The resource's destroy route moves it to the bin.
	app.Delete(ticket, nil).AssertRedirect("/tickets")
	app.Get(ticket).AssertNotFound()
	app.Get(ticket + "/edit").AssertNotFound()
}

func TestAnEditNeedsASubject(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)
	app.Seed("StorySeeder")
	ticket := ticketURL(t, app, "Front wheel arrived bent")
	app.Put(ticket, map[string]any{"subject": "", "priority": "urgent"}).
		AssertSessionHasErrors(map[string]string{"subject": "A ticket needs a subject."})
}
