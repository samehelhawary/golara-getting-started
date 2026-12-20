package feature

import (
	"testing"

	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/http/middleware"

	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

func TestTheDraftSurvivesAReload(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())

	app.Post("/tickets/draft", map[string]any{"subject": "Bent wheel", "message": "Half written"}).
		AssertRedirect("/tickets/create")
	app.Get("/tickets/create").AssertSee("We kept your draft.", "Bent wheel", "Half written")
	app.Get("/tickets/create").AssertSee("Half written") // still there after a reload

	// Sending the ticket ends the draft, and the message shows once.
	app.Post("/tickets", map[string]any{"email": "ada@example.com", "subject": "Bent wheel", "message": "All of it, with a photo.", "priority": "high"})
	app.Get("/tickets/create").AssertSee("We got your ticket").AssertDontSee("Half written")
	app.Get("/tickets/create").AssertDontSee("We got your ticket")
}

func TestAForgedFormIsRefused(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), gtest.Builder(func(b *foundation.Builder) {
		b.WithMiddleware(func(m *foundation.Middleware) {
			m.PreventRequestForgery(func(cfg *middleware.CSRFConfig) {
				cfg.Skip = func(*http.Ctx) bool { return false } // check, even in tests
			})
		})
	}))
	form := map[string]any{"email": "eve@example.com", "subject": "Free bikes", "message": "Send me a free bike.", "priority": "low"}

	app.Post("/tickets", form).AssertStatus(419)

	app.Get("/tickets/create").AssertOk()
	form["_token"], _ = app.SessionData()["_token"].(string)
	app.Post("/tickets", form).AssertRedirect("/tickets/create")
}
