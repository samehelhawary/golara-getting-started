package feature

import (
	"fmt"
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/notify"
	gtest "github.com/samehelhawary/golara-framework/testing"
	"github.com/samehelhawary/golara-framework/workflow"

	"helpdesk/app/desk"
	"helpdesk/app/enums"
	"helpdesk/app/models"
	"helpdesk/app/notifications"
	"helpdesk/bootstrap"
)

// In tests the queue is "sync" and the workflow store is in memory: the
// whole run happens inside the requests, step by step, as on the worker.
func refundApp(t *testing.T) (*gtest.App, *notify.NotificationFake, *models.Ticket) {
	t.Helper()
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	sent := gtest.FakeNotifications(app)
	app.Seed("StorySeeder")
	recordBroadcasts(app)
	old := desk.BankTakes
	desk.BankTakes = 0 // no waiting for the pretend bank
	t.Cleanup(func() { desk.BankTakes = old })
	return app, sent, newcomer(t, app)
}

func lastRefund(t *testing.T, app *gtest.App) *models.Refund {
	t.Helper()
	r, found, err := strata.Query[*models.Refund](app.Context()).OrderByDesc(models.RefundColID).First(app.Context())
	if err != nil || !found {
		t.Fatalf("no refund: %v", err)
	}
	return r
}

func TestARefundWaitsForAManagerThenIsPaid(t *testing.T) {
	app, sent, ticket := refundApp(t)
	agent := signIn(t, app)
	url := fmt.Sprintf("/tickets/%d", ticket.ID)

	app.Post(url+"/refunds", map[string]any{"amount": "45.50", "reason": "The pads were faulty."}).
		AssertSessionHasNoErrors().AssertRedirect(url)
	refund := lastRefund(t, app)
	if refund.Amount != 4550 || refund.Status != models.RefundWaiting || refund.RunID == nil {
		t.Fatalf("asked: %+v", refund)
	}
	// The run asked the managers, then stopped to wait for them.
	managers, err := strata.Query[*models.User](app.Context()).Where(models.UserColRole, enums.RoleAdmin).Count(app.Context())
	if err != nil {
		t.Fatal(err)
	}
	notify.AssertSentTimes[notifications.RefundAsked](t, sent, int(managers))
	if info, _ := workflow.Find(app.Context(), *refund.RunID); info.Status != workflow.StatusWaiting {
		t.Fatalf("the run is %s, not waiting", info.Status)
	}

	manager := signInAdmin(t, app)
	app.Get(url).AssertOk().AssertSee("Waiting for a manager").AssertSee("Approve")
	app.Post(fmt.Sprintf("/refunds/%d/approve", refund.ID), nil).AssertRedirect(url)

	refund = lastRefund(t, app)
	if refund.Status != models.RefundPaid || refund.Payment == nil || *refund.DecidedBy != manager.ID {
		t.Fatalf("approved: %+v", refund)
	}
	info, err := workflow.Find(app.Context(), *refund.RunID)
	var payment string
	if err != nil || info.Status != workflow.StatusCompleted || info.DecodeOutput(&payment) != nil || payment != *refund.Payment {
		t.Fatalf("the run: %+v, %v", info.RunRecord, err)
	}
	// The run went through Handle again from the top, but "ask the
	// managers" ran once: its result was saved.
	notify.AssertSentTimes[notifications.RefundAsked](t, sent, int(managers))
	app.ActingAs(agent).Get(url).AssertSee("Paid").
		AssertSee("asked to refund 45.50 €").AssertSee("approved the refund of 45.50 €").AssertSee("paid the refund of 45.50 €")
}

func TestOnlyManagersDecide(t *testing.T) {
	app, _, ticket := refundApp(t)
	signIn(t, app)
	app.Post(fmt.Sprintf("/tickets/%d/refunds", ticket.ID), map[string]any{"amount": "20", "reason": "Late parcel."})
	refund := lastRefund(t, app)

	app.Post(fmt.Sprintf("/refunds/%d/approve", refund.ID), nil).AssertForbidden()
	app.Post(fmt.Sprintf("/refunds/%d/decline", refund.ID), nil).AssertForbidden()
	signInAdmin(t, app)
	app.Post(fmt.Sprintf("/refunds/%d/decline", refund.ID), nil).AssertSessionHas("status", "Declined.")
	app.Post(fmt.Sprintf("/refunds/%d/approve", refund.ID), nil).AssertSessionHas("status", "Someone decided first.")
	if r := lastRefund(t, app); r.Status != models.RefundDeclined || r.Payment != nil {
		t.Errorf("declined, then approved: %+v", r)
	}
}

func TestAWithdrawnRefundStopsItsRun(t *testing.T) {
	app, _, ticket := refundApp(t)
	signIn(t, app)
	app.Post(fmt.Sprintf("/tickets/%d/refunds", ticket.ID), map[string]any{"amount": "20", "reason": "Late parcel."})
	refund := lastRefund(t, app)

	signIn(t, app) // another agent
	app.Post(fmt.Sprintf("/refunds/%d/withdraw", refund.ID), nil).AssertForbidden()
	app.ActingAs(refundAgent(t, app, refund)).Post(fmt.Sprintf("/refunds/%d/withdraw", refund.ID), nil).AssertSessionHas("status", "Withdrawn.")
	if info, _ := workflow.Find(app.Context(), *refund.RunID); info.Status != workflow.StatusCancelled {
		t.Errorf("the run is %s, not cancelled", info.Status)
	}
	app.Get(fmt.Sprintf("/tickets/%d", ticket.ID)).AssertOk().AssertSee("withdrew the refund of")
	signInAdmin(t, app)
	app.Post(fmt.Sprintf("/refunds/%d/approve", refund.ID), nil).AssertSessionHas("status", "Someone decided first.")
}

func refundAgent(t *testing.T, app *gtest.App, r *models.Refund) *models.User {
	t.Helper()
	u, _, err := strata.Query[*models.User](app.Context()).Find(app.Context(), *r.AgentID)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestARefundIsInEurosAndCents(t *testing.T) {
	app, _, ticket := refundApp(t)
	signIn(t, app)
	url := fmt.Sprintf("/tickets/%d/refunds", ticket.ID)
	app.Post(url, map[string]any{"amount": "45.555", "reason": "x"}).
		AssertSessionHasErrors(map[string]any{"amount": "Euros and cents, like 45.50."})
	app.Post(url, map[string]any{"amount": "0.50", "reason": "x"}).
		AssertSessionHasErrors(map[string]any{"amount": "Between 1 € and 2000 €. More than that needs a phone call."})
	app.Post(url, map[string]any{"amount": "12"}).
		AssertSessionHasErrors(map[string]any{"reason": "Say why, for the manager."})
}
