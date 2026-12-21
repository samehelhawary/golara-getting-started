package feature

import (
	"errors"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/cache"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/cachestore"
)

// Our own cache driver (episode 72) counts hits and misses, and keeps
// everything the store inside it can do: values, counters, tags, locks.
// The whole suite runs on it: .env.testing has CACHE_STORE=counted.
func TestCacheStore(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	ctx := app.Context()
	store, err := app.Cache().Store()
	if err != nil {
		t.Fatal(err)
	}
	counting, ok := cachestore.Of(store)
	if !ok {
		t.Fatalf("the default store is a %T, not ours", store)
	}
	repo, err := app.Cache().Repository()
	if err != nil {
		t.Fatal(err)
	}

	before := counting.Stats()
	if _, ok, _ := cache.Get[string](ctx, repo, "nothing here"); ok {
		t.Fatal("found a value that was never put")
	}
	if err := cache.Put(ctx, repo, "greeting", "hello", time.Minute); err != nil {
		t.Fatal(err)
	}
	if got, ok, err := cache.Get[string](ctx, repo, "greeting"); err != nil || !ok || got != "hello" {
		t.Fatalf("Get = %q, %v, %v", got, ok, err)
	}
	after := counting.Stats()
	if hits, misses := after.Hits-before.Hits, after.Misses-before.Misses; hits != 1 || misses != 1 {
		t.Errorf("%d hits and %d misses, want 1 and 1", hits, misses)
	}

	// What the store inside does still works through ours.
	if n, err := repo.Increment(ctx, "visits", 2); err != nil || n != 2 {
		t.Errorf("Increment = %d, %v", n, err)
	}
	if _, err := repo.Tags("articles"); errors.Is(err, cache.ErrTagsNotSupported) {
		t.Error("the tags of the store inside are lost")
	}
	first, _ := repo.Lock("report", time.Minute)
	second, _ := repo.Lock("report", time.Minute)
	if ok, _ := first.Get(ctx); !ok {
		t.Error("the first lock was not acquired")
	}
	if ok, _ := second.Get(ctx); ok {
		t.Error("the second lock was acquired while the first held it")
	}
}

// The dashboard shows the counts.
func TestTheDashboardShowsTheCache(t *testing.T) {
	app := newApp(t, gtest.RefreshDatabase())
	signInAdmin(t, app)
	res := app.Get("/manager").AssertOk().AssertBridge("Manager/Dashboard")
	page, _ := res.BridgePage()
	stats, _ := page.Props["cache"].(map[string]any)
	for _, key := range []string{"hits", "misses", "since"} {
		if _, ok := stats[key]; !ok {
			t.Errorf("cache has no %s: %#v", key, page.Props["cache"])
		}
	}
}
