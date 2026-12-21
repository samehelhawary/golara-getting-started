package feature

import (
	"fmt"
	"strings"
	"testing"

	"github.com/samehelhawary/golara-framework/feature"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	"helpdesk/app/models"
	"helpdesk/bootstrap"
	"helpdesk/database/factories"
)

// With the flag, an agent sees suggested replies for the ticket; without
// it, nothing changes.
func TestSuggestedRepliesBehindTheFlag(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Seed("StorySeeder")
	ticket, agent := bentWheel(t, app)
	app.ActingAs(agent)
	page := fmt.Sprintf("/tickets/%d", ticket.ID)

	feature.Fake(t, map[string]any{desk.SuggestedReplies: false})
	app.Get(page).AssertOk().AssertDontSee("Suggested replies")

	feature.Fake(t, map[string]any{desk.SuggestedReplies: true})
	app.Get(page).AssertOk().AssertSee("Suggested replies", "I'm sorry it arrived like this.")
}

// The first check decides, and the database keeps it. Customers never get it.
func TestTheFirstCheckDecides(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	ctx := app.Context()
	agent, err := factories.UserFactory.CreateOne(ctx, "agent")
	if err != nil {
		t.Fatal(err)
	}
	customer, err := factories.UserFactory.CreateOne(ctx)
	if err != nil {
		t.Fatal(err)
	}
	first := feature.For(agent).Active(ctx, desk.SuggestedReplies)
	app.AssertDatabaseHas("features", map[string]any{"name": desk.SuggestedReplies, "scope": fmt.Sprintf("models.User|%d", agent.ID)})
	for range 20 {
		if feature.For(agent).Active(ctx, desk.SuggestedReplies) != first {
			t.Fatal("the answer changed")
		}
	}
	if feature.For(customer).Active(ctx, desk.SuggestedReplies) {
		t.Error("a customer got suggested replies")
	}
}

// A manager turns it on for one agent, then for the whole desk team,
// without a deploy.
func TestManagersTurnItOn(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	ctx := app.Context()
	agents, err := factories.UserFactory.Count(3).Create(ctx, "agent")
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range agents {
		if err := feature.For(a).Deactivate(ctx, desk.SuggestedReplies); err != nil {
			t.Fatal(err)
		}
	}
	signInAdmin(t, app)

	app.PutJSON(fmt.Sprintf("/manager/agents/%d/suggestions", agents[0].ID), map[string]any{"on": true}).AssertRedirect("/manager/agents")
	on := func() string {
		var s []string
		for _, a := range agents {
			s = append(s, fmt.Sprint(feature.For(a).Active(ctx, desk.SuggestedReplies)))
		}
		return strings.Join(s, " ")
	}
	if got := on(); got != "true false false" {
		t.Fatalf("after one: %s", got)
	}
	app.PostJSON("/manager/agents/suggestions", nil).AssertRedirect("/manager/agents")
	if got := on(); got != "true true true" {
		t.Fatalf("after the desk: %s", got)
	}
	app.PutJSON(fmt.Sprintf("/manager/agents/%d/suggestions", agents[1].ID), map[string]any{"on": false})
	if got := on(); got != "true false true" {
		t.Fatalf("after one off: %s", got)
	}
}

// Suggestions follow the subject's words, then a general one.
func TestSuggestionsFollowTheSubject(t *testing.T) {
	got := desk.Suggest(&models.Ticket{Subject: "Front wheel arrived bent"})
	if len(got) != 2 || !strings.Contains(got[0], "/help/damaged-parcel") {
		t.Errorf("bent wheel: %q", got)
	}
	if got := desk.Suggest(&models.Ticket{Subject: "Question about my invoice"}); len(got) != 1 {
		t.Errorf("invoice: %q", got)
	}
}
