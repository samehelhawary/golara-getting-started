// Package config adjusts the application's configuration: the source
// framework's config/*.php files.
//
// Golara builds every configuration section (app, auth, cache, database,
// filesystems, mail, queue, session, …) from the environment (.env) with
// the source framework's defaults, so most applications only edit .env.
// Configure runs after that, before the services are built: set the
// values .env cannot express here.
package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/samehelhawary/golara-framework/config"
	"github.com/samehelhawary/golara-framework/config/env"
)

// Configure sets application-specific configuration values.
func Configure(r *config.Repository) error {
	// The reporting database (episode 69): the managers' reports, apart
	// from the desk's own tables. A SQLite file, made the first time.
	reporting := env.String("REPORTING_DB_DATABASE", "database/reporting.sqlite")
	if err := sqliteFile(reporting); err != nil {
		return err
	}
	if err := r.Set("database.connections.reporting", map[string]any{
		"driver":   "sqlite",
		"database": reporting,
	}); err != nil {
		return err
	}

	// Which version is running (episode 78): the image is built with it
	// (APP_VERSION, git describe), and /health shows it.
	if err := r.Set("app.version", env.String("APP_VERSION", "dev")); err != nil {
		return err
	}

	// Where customers can write when they cannot send a ticket.
	// Our own cache store (episode 72): it counts the hits and the misses
	// of the store inside, Redis here. CACHE_STORE=counted uses it.
	if err := r.Set("cache.stores.counted", map[string]any{
		"driver": "counting",
		"store":  env.String("CACHE_COUNTED_STORE", "redis"),
	}); err != nil {
		return err
	}
	if err := r.Set("support.address", env.String("SUPPORT_ADDRESS", "help@example.com")); err != nil {
		return err
	}

	// config/services.php: the team's room in the chat tool, where urgent
	// tickets go (episode 43). Empty: no chat.
	if err := r.Set("services.chat.webhook", env.String("CHAT_WEBHOOK_URL", "")); err != nil {
		return err
	}
	// config/services.php: the company directory, for the customers'
	// company and time zone (episode 61).
	if err := r.Set("services.directory", map[string]any{
		"url":     env.String("DIRECTORY_URL", "http://directory:8083"),
		"key":     env.String("DIRECTORY_KEY", ""),
		"timeout": "2s",
	}); err != nil {
		return err
	}
	// config/services.php: where Porter's webhooks go, and the secret they
	// are signed with (episode 62). No address: no webhooks.
	if err := r.Set("services.webhooks", map[string]any{
		"url":    env.String("WEBHOOK_URL", ""),
		"secret": env.String("WEBHOOK_SECRET", ""),
	}); err != nil {
		return err
	}
	// config/filesystems.php: the application serves the public disk
	// (avatars) at /storage, so the private disk's signed links move to
	// /private: two disks can't share an address.
	if err := r.Set("filesystems.disks.public.serve", true); err != nil {
		return err
	}
	if err := r.Set("filesystems.disks.local.url", env.String("APP_URL", "http://localhost")+"/private"); err != nil {
		return err
	}

	// config/sanctum.php: API tokens start with "porter_", so a secret
	// scanner, such as the one of a Git host, knows a leaked one
	// (episode 60).
	if err := r.Set("apitokens.token_prefix", "porter_"); err != nil {
		return err
	}

	// config/auth.php: the "web" session guard signs in models.User
	// (registered in AppServiceProvider) through the "users" provider;
	// password reset tokens live in password_reset_tokens for 60
	// minutes, and a new one can be requested every 60 seconds.
	return r.Set("auth", map[string]any{
		"defaults": map[string]any{"guard": "web", "passwords": "users"},
		"guards": map[string]any{
			"web": map[string]any{"driver": "session", "provider": "users"},
		},
		"providers": map[string]any{
			"users": map[string]any{"driver": "strata", "model": "User"},
		},
		"passwords": map[string]any{
			"users": map[string]any{"provider": "users", "table": "password_reset_tokens", "expire": 60, "throttle": 60},
		},
		"password_timeout": 10800,
	})
}

// sqliteFile makes an empty SQLite database file if there is none yet:
// migrate creates the default connection's file only.
func sqliteFile(path string) error {
	if path == ":memory:" {
		return nil
	}
	if _, err := os.Stat(path); err == nil || !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, nil, 0o644) //nolint:gosec // a database file, as migrate makes it
}
