package controllers

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/samehelhawary/golara-framework/config"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/log"
)

// healthTimeout is how long each check may take (episode 76).
const healthTimeout = 2 * time.Second

// healthChecks are what a server of the help desk needs: its database,
// its cache, and its queue (both in Redis).
var healthChecks = map[string]func(ctx context.Context, app *foundation.App) error{
	"database": func(ctx context.Context, app *foundation.App) error {
		conn, err := app.DB().Connection()
		if err != nil {
			return err
		}
		return conn.Ping(ctx)
	},
	"cache": func(ctx context.Context, app *foundation.App) error {
		store, err := app.Cache().Repository()
		if err != nil {
			return err
		}
		return store.Put(ctx, "health-check", []byte("ok"), time.Minute)
	},
	"queue": func(ctx context.Context, app *foundation.App) error {
		conn, err := app.Queue().Connection()
		if err != nil {
			return err
		}
		_, err = conn.Size(ctx, "")
		return err
	},
}

// Health answers 200 when every check passes, and 503 otherwise, for a
// load balancer (episode 76). The checks run in parallel, so it answers
// within one timeout. It names a failed check, but the error goes only to
// the log: anyone can open the address.
func Health(c *http.Ctx) error {
	app := foundation.FromContext(c)
	results := make(map[string]string, len(healthChecks))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for name, check := range healthChecks {
		wg.Go(func() {
			err := withTimeout(c, healthTimeout, func(ctx context.Context) error { return check(ctx, app) })
			result := "ok"
			if err != nil {
				result = "failed"
				log.Warn(c, "health check failed", "check", name, "error", err)
			}
			mu.Lock()
			results[name] = result
			mu.Unlock()
		})
	}
	wg.Wait()

	status, overall := 200, "ok"
	if slices.Contains(slices.Collect(maps.Values(results)), "failed") {
		status, overall = 503, "failed"
	}
	c.W.Header().Set("Cache-Control", "no-store")
	// The version (episode 78): during an update, which one answered.
	version := config.Get(app.Config(), "app.version", "dev")
	return c.JSON(status, map[string]any{"status": overall, "checks": results, "version": version})
}

// withTimeout gives up on fn after d, even when fn ignores its context.
func withTimeout(ctx context.Context, d time.Duration, fn func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, d)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- fn(ctx) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
