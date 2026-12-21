package feature

import (
	"testing"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

func TestEachRequestHasANumber(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	signIn(t, app)

	res := app.Get("/tickets").AssertOk().AssertHeader("X-Frame-Options", "SAMEORIGIN")
	id := res.Header().Get("X-Request-Id")
	if len(id) != 32 {
		t.Fatalf("request id %q, want 32 characters", id)
	}
	res.AssertSee("Request " + id)

	// A number that a proxy sent is kept.
	app.Get("/tickets", map[string]string{"X-Request-Id": "from-the-proxy"}).
		AssertHeader("X-Request-Id", "from-the-proxy").
		AssertSee("Request from-the-proxy")
}
