---
name: write-a-feature-test
description: Write a feature test that boots the application and sends requests in-process. Use for every new route, controller or behaviour change.
---

# Write a feature test

Feature tests live in `tests/feature` (package `feature`); `golara make:test PostTest` writes one.

```go
package feature

import (
	"testing"
	gtest "github.com/samehelhawary/golara-framework/testing"
	"github.com/samehelhawary/golara-framework/vite"

	"helpdesk/bootstrap"
	"helpdesk/database/factories"
)

func TestUsersCanCreatePosts(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	vite.Fake(t) // pages render without built assets
	user, err := factories.UserFactory.CreateOne(app.Context())
	if err != nil {
		t.Fatal(err)
	}
	app.ActingAs(user).
		Post("/posts", map[string]any{"title": "Hello", "body": "Text"}).
		AssertSessionHasNoErrors().
		AssertRedirect("/posts")

	app.AssertDatabaseHas("posts", map[string]any{"title": "Hello"})
}
```

- `gtest.RefreshDatabase()` migrates an in-memory database, and rolls back after each test.
- `ActingAs(user)` signs the requests in.
- `vite.Fake(t)` lets pages render in tests without `npm run build`. Without it, a page answers 500 ("Vite manifest not found").
- For a page, `app.Get("/posts").AssertOk().AssertSee("Hello")`.
- `AssertSessionHasErrors([]string{"title"})` checks validation.
- Run with `go test ./...`. Tests run against SQLite in memory, with mail and queues faked by `.env.testing`.

Read more: `golara docs testing/http`, `golara docs testing/database`, `golara docs testing/mocking`.
