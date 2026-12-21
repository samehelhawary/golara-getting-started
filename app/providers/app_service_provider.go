// Package providers holds the application's service providers.
package providers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/auth/gate"
	"github.com/samehelhawary/golara-framework/cache/ratelimit"
	"github.com/samehelhawary/golara-framework/contrib/aws/s3"
	"github.com/samehelhawary/golara-framework/contrib/pusher"
	"github.com/samehelhawary/golara-framework/contrib/vips"
	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/events"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/cachestore"
	"helpdesk/app/enums"
	"helpdesk/app/listeners"
	"helpdesk/app/models"
	"helpdesk/app/notifications/chat"
	"helpdesk/app/policies"
	"helpdesk/resources/mailtheme"
)

// AppServiceProvider registers and boots the application's services.
type AppServiceProvider struct{}

// Register registers services.
func (AppServiceProvider) Register(ctx context.Context, app *foundation.App) error {
	// The "users" provider of config/auth signs in models.User.
	foundation.AuthModel[*models.User](app, "User")
	// Disks with the "s3" driver: the s3 disk of config/filesystems.
	s3.Register(app.Storage())
	// Our own cache driver, "counting": it counts hits and misses around
	// another store (episode 72).
	cachestore.Register(app.Cache())
	// Pictures with libvips when the app is built with "-tags vips", as in
	// golara dock: several times faster for photos. Elsewhere (go test on
	// your computer, without cgo) they stay with the pure Go driver.
	if err := vips.Register(app.Images(), vips.Options{}); err == nil {
		app.Images().SetDefaultDriver(vips.Name)
	} else if !errors.Is(err, vips.ErrNotBuilt) {
		return err
	}
	return nil
}

// Boot bootstraps services.
func (AppServiceProvider) Boot(ctx context.Context, app *foundation.App) error {
	// Porter's mail theme; MAIL_MARKDOWN_THEME=porter in .env picks it.
	app.Mail().Markdown().AddTheme(mailtheme.Name, mailtheme.CSS)
	// Our own notification channel: messages in the team's chat tool.
	app.Notifications().Extend(chat.Name, chat.Channel{Timeout: 5 * time.Second})
	limiters(app)
	// The names stored in commentable_type. Strata stores these, never Go
	// type names, so renaming a type does not break old rows.
	strata.MorphAlias[*models.Ticket]("ticket")
	// The history of every ticket.
	strata.MustObserve[*models.Ticket](models.TicketObserver{})
	strata.MorphAlias[*models.Customer]("customer")

	// A new ticket left without a status or priority gets the default of
	// its column ("new", "normal"), not the empty string of Go.
	if err := strata.UseDatabaseDefaults[*models.Ticket](models.TicketColStatus, models.TicketColPriority); err != nil {
		return err
	}

	// Who may do what: the policies of app/policies ("golara gen policies"
	// lists them), and one gate of its own: only admins run the team.
	policies.RegisterPolicies(app.Gate())
	app.Gate().Define("manage-team", gate.Func(func(ctx context.Context, user *models.User) gate.Response {
		return gate.When(user.Role == enums.RoleAdmin)
	}))

	// The listeners of app/listeners ("golara gen events" lists them).
	listeners.RegisterListeners(app.Events())

	// Broadcast events go to the WebSocket server over the Pusher protocol
	// (BROADCAST_CONNECTION=pusher, episode 54).
	pusher.Register(app.Broadcast())

	// Every sign-in, with the password or the "remember me" cookie,
	// keeps the previous one in the session and stores the new one.
	events.Listen(app.Events(), func(ctx context.Context, e auth.Login) error {
		user, ok := e.User.(*models.User)
		if !ok {
			return nil
		}
		if c := http.FromContext(ctx); c != nil && user.LastLoginAt != nil {
			c.Session().Put("last_login", user.LastLoginAt.Format(time.RFC3339))
		}
		now := chrono.Now(ctx)
		user.LastLoginAt = &now
		return strata.Save(ctx, user)
	})

	// Write slow queries to the log, once for the whole app. With the
	// request's context, the line has the request ID too.
	conn, err := app.DB().Connection()
	if err != nil {
		return err
	}
	conn.Listen(func(ctx context.Context, e database.QueryExecuted) {
		if e.Time > 100*time.Millisecond {
			slog.WarnContext(ctx, "slow query", "sql", e.SQL, "ms", e.Time.Milliseconds())
		}
	})
	return nil
}

// limiters names the rate limits that routes use with "throttle:name".
func limiters(app *foundation.App) {
	// New tickets: a signed-in customer by their account, a guest by their
	// IP. Three a minute is plenty for a person and slows down a script.
	app.RateLimiter().For("tickets", func(c *http.Ctx) []ratelimit.Limit {
		if u, err := auth.User(c); err == nil && u != nil {
			return []ratelimit.Limit{ratelimit.PerMinute(3).By(fmt.Sprint("user|", u.AuthIdentifier()))}
		}
		return []ratelimit.Limit{ratelimit.PerMinute(3).By(c.IP())}
	})
	// New accounts: ten an hour from one address, and three a minute.
	app.RateLimiter().For("signup", func(c *http.Ctx) []ratelimit.Limit {
		return []ratelimit.Limit{
			ratelimit.PerMinute(3).By("minute|" + c.IP()),
			ratelimit.PerHour(10).By("hour|" + c.IP()),
		}
	})
}
