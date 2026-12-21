package feature

import (
	"fmt"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/notify"
	gtest "github.com/samehelhawary/golara-framework/testing"
	"github.com/samehelhawary/golara-framework/workflow/workflowtest"

	"helpdesk/app/models"
	"helpdesk/app/notifications"
	"helpdesk/app/workflows"
)

// waitingRefund saves a refund that waits for a manager, without a run:
// the tests start its workflow themselves, on a clock of their own.
func waitingRefund(t *testing.T, app *gtest.App, ticket *models.Ticket, cents int) *models.Refund {
	t.Helper()
	agent := signIn(t, app)
	r := &models.Refund{TicketID: ticket.ID, AgentID: &agent.ID, Amount: cents, Reason: "Late parcel.", Status: models.RefundWaiting}
	if err := strata.Save(app.Context(), r); err != nil {
		t.Fatal(err)
	}
	return r
}

func refundNow(t *testing.T, app *gtest.App, id int64) *models.Refund {
	t.Helper()
	r, _, err := strata.Query[*models.Refund](app.Context()).Find(app.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// Three days pass in milliseconds: workflowtest's clock moves, and the
// run's timers come due.
func TestNobodyDecidesASmallRefund(t *testing.T) {
	app, _, ticket := refundApp(t)
	refund := waitingRefund(t, app, ticket, 4500)
	run := workflowtest.Start(t, workflows.Refund{RefundID: refund.ID},
		workflowtest.Context(app.Context()),
		workflowtest.MockStep("start the reminders", nil), // its own test, below
	)
	run.AssertWaiting("manager")

	run.Travel(3*24*time.Hour - time.Minute).AssertWaiting("manager")
	run.Travel(time.Minute).AssertCompleted().AssertStepRan("nobody decided").AssertStepRan("pay")
	if r := refundNow(t, app, refund.ID); r.Status != models.RefundPaid || r.DecidedBy != nil {
		t.Errorf("after three days: %+v", r)
	}
}

func TestNobodyDecidesABigRefund(t *testing.T) {
	app, _, ticket := refundApp(t)
	refund := waitingRefund(t, app, ticket, 12000)
	workflowtest.Start(t, workflows.Refund{RefundID: refund.ID},
		workflowtest.Context(app.Context()), workflowtest.MockStep("start the reminders", nil)).
		Travel(3 * 24 * time.Hour).AssertCompleted().AssertStepNotRan("pay")
	if r := refundNow(t, app, refund.ID); r.Status != models.RefundExpired {
		t.Errorf("after three days: %+v", r)
	}
	app.Get(ticketPath(ticket)).AssertSee("Nobody decided").AssertSee("let the refund of 120.00 € expire: nobody decided in 3 days")
}

func TestTheManagersAreRemindedUntilSomeoneDecides(t *testing.T) {
	app, sent, ticket := refundApp(t)
	refund := waitingRefund(t, app, ticket, 4500)
	run := workflowtest.Start(t, workflows.RefundReminders{RefundID: refund.ID}, workflowtest.Context(app.Context()))
	run.AssertSleeping()
	notify.AssertNothingSent(t, sent)

	run.Travel(24 * time.Hour).AssertStepRan("remind, day 1").AssertSleeping()
	notify.AssertSentTo(t, sent, margaret(t, app), func(n notifications.RefundAsked, _ []string) bool { return n.Reminder })

	// A manager decides on the second day: no more reminders.
	refund.Status = models.RefundApproved
	if err := strata.Save(app.Context(), refund); err != nil {
		t.Fatal(err)
	}
	run.Travel(24 * time.Hour).AssertCompleted()
	notify.AssertSentTimes[notifications.RefundAsked](t, sent, 1)
}

// margaret is the seeded manager.
func margaret(t *testing.T, app *gtest.App) *models.User {
	t.Helper()
	u, found, err := strata.Query[*models.User](app.Context()).Where(models.UserColEmail, "margaret.hamilton@northlight.test").First(app.Context())
	if err != nil || !found {
		t.Fatalf("no Margaret: %v", err)
	}
	return u
}

func ticketPath(t *models.Ticket) string { return fmt.Sprintf("/tickets/%d", t.ID) }
