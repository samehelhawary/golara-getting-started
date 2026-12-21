package feature

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/support/chrono"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/desk"
	"helpdesk/app/http/controllers"
	"helpdesk/bootstrap"
)

// numbersEvent is one event of the numbers stream, as the browser gets it.
func numbersEvent(n desk.Numbers) string {
	return fmt.Sprintf("event: numbers\nretry: 2000\ndata: {\"open\":%d,\"late\":%d,\"solved_today\":%d}\n\n", n.Open, n.Late, n.SolvedToday)
}

// The stream sends the numbers at once, then again when a ticket comes in,
// and nothing while they stay the same. It ends when the page is closed:
// here, when the request's context ends.
func TestTheDeskNumbersStream(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeMail(app)
	app.Seed("StorySeeder")
	signIn(t, app)
	defer func(every time.Duration) { controllers.NumbersEvery = every }(controllers.NumbersEvery)
	controllers.NumbersEvery = 10 * time.Millisecond

	before, err := desk.CountNumbers(app.Context(), chrono.Now(app.Context()))
	if err != nil {
		t.Fatal(err)
	}
	after := before
	after.Open++

	// The page stays open for 600 ms, then the browser goes away.
	var cancel context.CancelFunc = func() {}
	app.WithContext(func(ctx context.Context) context.Context {
		ctx, cancel = context.WithTimeout(ctx, 600*time.Millisecond)
		return ctx
	})
	defer func() { cancel() }()
	go func() {
		time.Sleep(200 * time.Millisecond) // the page has its first numbers by now
		newcomer(t, app)
	}()

	app.Get("/tickets/numbers").
		AssertOk().
		AssertHeader("Content-Type", "text/event-stream").
		AssertStreamedContent(numbersEvent(before) + numbersEvent(after))
}

// Only the desk may listen.
func TestTheNumbersAreForAgents(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Get("/tickets/numbers").AssertRedirect("/login")
}
