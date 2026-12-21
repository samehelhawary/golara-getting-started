package feature

import (
	"encoding/json"
	stdhttp "net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/samehelhawary/golara-framework/bridge"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

// The status page is public, and says what the rules promise.
func TestTheStatusPageIsPublic(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	app.Get("/status").AssertOk().AssertBridge("Status", map[string]any{
		"status.promises.0.priority": "Urgent",
		"status.promises.0.within":   "2 hours",
		"status.promises.3.within":   "3 working days",
		"status.holidays.0.name":     "Christmas Day",
	})

	// Its reload each minute is a Bridge visit: JSON, not a full load.
	bridgeVisit(app, bridgeVersion(t, app, "/status"), "/status", map[string]string{
		"X-Bridge-Partial-Component": "Status", "X-Bridge-Partial-Data": "status",
	}).AssertOk().AssertBridge("Status")
}

// withSSR points the app at a stand-in SSR server, which counts the pages
// it renders. Bridge's default is the whole process's, so it is put back
// after the test.
func withSSR(t *testing.T) (gtest.Option, *atomic.Int32) {
	t.Helper()
	var renders atomic.Int32
	srv := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		var page struct{ Component string }
		_ = json.NewDecoder(r.Body).Decode(&page)
		renders.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"head": []string{"<title>Rendered</title>"},
			"body": "<main>rendered " + page.Component + "</main>",
		})
	}))
	before := bridge.Default()
	t.Cleanup(func() { srv.Close(); bridge.SetDefault(before) })
	return gtest.Config("bridge.ssr.url", srv.URL), &renders
}

// The SSR server renders the status page: its HTML is in the first answer.
// The managers' pages are left to the browser.
func TestTheStatusPageIsRenderedOnTheServer(t *testing.T) {
	url, renders := withSSR(t)
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), gtest.Config("bridge.ssr.enabled", true), url)

	app.Get("/status").AssertOk().AssertSeeHTML("<title>Rendered</title>", "<main>rendered Status</main>")
	if renders.Load() != 1 {
		t.Fatalf("%d renders, want 1", renders.Load())
	}

	signInAdmin(t, app)
	app.Get("/manager").AssertOk().AssertDontSeeHTML("<main>rendered")
	if renders.Load() != 1 {
		t.Errorf("the dashboard went to the SSR server: %d renders", renders.Load())
	}
}
