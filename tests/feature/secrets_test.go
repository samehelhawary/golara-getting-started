package feature

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/samehelhawary/golara-framework/crypt"
	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/query"
	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/models"
	"helpdesk/database/factories"
)

// users is the users table, read and written without the model.
func users(t *testing.T, app *gtest.App) *query.Builder {
	t.Helper()
	conn, err := database.ManagerFrom(app.Context()).Connection()
	if err != nil {
		t.Fatal(err)
	}
	return query.Table(conn, "users")
}

// rawChatRoom is the column as the database holds it.
func rawChatRoom(t *testing.T, app *gtest.App, id int64) string {
	t.Helper()
	ctx := app.Context()
	v, err := users(t, app).Where("id", id).Value(ctx, "chat_webhook_url")
	if err != nil {
		t.Fatal(err)
	}
	s, _ := v.(string)
	return s
}

// The agent's chat room address is stored encrypted: the database holds a
// secret that nobody can read there, and the app reads it (episode 71).
func TestTheChatRoomIsASecret(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	agent, err := factories.UserFactory.CreateOne(app.Context(), "agent")
	if err != nil {
		t.Fatal(err)
	}
	room := "https://chat.example.com/hooks/grace"
	app.ActingAs(agent).Put("/profile/chat", map[string]any{"chat_webhook_url": room}).AssertSessionHasNoErrors()

	raw := rawChatRoom(t, app, agent.ID)
	if raw == "" || strings.Contains(raw, "chat.example.com") {
		t.Fatalf("the database holds %q", raw)
	}
	again, _, err := strata.Find[*models.User](app.Context(), agent.ID)
	if err != nil || again.ChatWebhookURL.Get() == nil || *again.ChatWebhookURL.Get() != room {
		t.Errorf("the app reads %v, %v", again.ChatWebhookURL.Get(), err)
	}
	// It isn't in the user's JSON either.
	app.Get("/profile").AssertOk()
	if b, _ := again.MarshalJSON(); strings.Contains(string(b), "chat.example.com") {
		t.Errorf("JSON shows the room: %s", b)
	}
}

// After a key change, with the old key in APP_PREVIOUS_KEYS, the secrets
// still open, and secrets:reencrypt moves them to the new key.
func TestSecretsMoveToANewKey(t *testing.T) {
	old := crypt.GenerateKey(crypt.AES256CBC)
	key := crypt.GenerateKey(crypt.AES256CBC)
	b64 := func(k []byte) string { return "base64:" + base64.StdEncoding.EncodeToString(k) }
	app := newApp(t, gtest.RefreshDatabase(),
		gtest.Config("app.key", b64(key)), gtest.Config("app.previous_keys", []any{b64(old)}))

	agent, err := factories.UserFactory.CreateOne(app.Context(), "agent")
	if err != nil {
		t.Fatal(err)
	}
	// A room saved before the key change: encrypted with the old key.
	oldEnc, _ := crypt.New(old, crypt.AES256CBC)
	payload, err := oldEnc.EncryptString("https://chat.example.com/hooks/old")
	if err != nil {
		t.Fatal(err)
	}
	ctx := app.Context()
	if _, err := users(t, app).Where("id", agent.ID).
		Update(ctx, map[string]any{"chat_webhook_url": payload}); err != nil {
		t.Fatal(err)
	}

	app.Command("secrets:reencrypt").ExpectsOutputToContain("1 secret encrypted with the current key.").AssertExitCode(0)

	newEnc, _ := crypt.New(key, crypt.AES256CBC) // the new key alone, no previous keys
	if room, err := newEnc.DecryptString(rawChatRoom(t, app, agent.ID)); err != nil || room != "https://chat.example.com/hooks/old" {
		t.Errorf("with the new key alone: %q, %v", room, err)
	}
}

// The small helpers: euros, plurals, names from addresses and from files.
func TestTidyTexts(t *testing.T) {
	if got := (&models.Refund{Amount: 4550}).Euros(); got != "€45.50" {
		t.Errorf("Euros() = %q", got)
	}

	app := newApp(t, gtest.RefreshDatabase())
	files := gtest.FakeStorage(app, "local")
	signInAdmin(t, app)
	app.Post("/customers/import", map[string]any{"file": gtest.FakeFile("customers.csv", []byte(
		"name,email\n  ADA   LOVELACE  , Ada.Byron@Example.com\nAda McLeod,ada.mcleod@example.com\n"), "text/csv")}).
		AssertSessionHasNoErrors()
	app.AssertDatabaseHas("customers", map[string]any{"email": "ada.byron@example.com", "name": "Ada Lovelace"}).
		AssertDatabaseHas("customers", map[string]any{"email": "ada.mcleod@example.com", "name": "Ada McLeod"})
	files.AssertCount(t, "imports", 0)
}
