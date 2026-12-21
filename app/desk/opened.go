package desk

import (
	"context"
	"strconv"

	"github.com/samehelhawary/golara-framework/cache"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/enums"
	"helpdesk/app/models"
	"helpdesk/app/tenant"
)

// FindOpened loads a new ticket and its customer for the listeners of
// TicketOpened. A ticket deleted in the meantime is nil: nothing to do.
func FindOpened(ctx context.Context, id int64) (*models.Ticket, error) {
	ticket, found, err := strata.Query[*models.Ticket](ctx).With(models.TicketRel.Customer).Find(ctx, id)
	if err != nil || !found {
		return nil, err
	}
	return ticket, nil
}

// urls builds addresses: the request's in a request, else APP_URL's (a
// worker has no request).
func urls(ctx context.Context) routing.URL {
	if c, ok := ctx.(*http.Ctx); ok {
		return routing.URLFor(c)
	}
	return foundation.FromContext(ctx).URL().For(nil)
}

// FollowLink is the signed link a customer follows the ticket with,
// without signing in.
func FollowLink(ctx context.Context, ticket int64) (string, error) {
	return urls(ctx).TemporarySignedRouteFor("tickets.follow", FollowLinkLife, ticket)
}

// DueText is when the ticket is answered, as the mail and the page say it.
func DueText(ticket *models.Ticket) string {
	return ticket.DueAt.Format("Mon 2 Jan 15:04")
}

// openedKey is the cache key of a day's count of new tickets.
//
// Each shop counts apart (episode 69): the key starts with the shop.
func openedKey(ctx context.Context, day string, p enums.Priority) string {
	shop, _ := tenant.ShopID(ctx)
	return "tickets:opened:" + strconv.FormatInt(shop, 10) + ":" + day + ":" + string(p)
}

// CountOpened adds a new ticket to today's count of its priority.
func CountOpened(ctx context.Context, ticket *models.Ticket) error {
	repo, err := foundation.FromContext(ctx).Cache().Repository()
	if err != nil {
		return err
	}
	_, err = repo.Increment(ctx, openedKey(ctx, chrono.Now(ctx).Format("2006-01-02"), ticket.Priority), 1)
	return err
}

// Opened is a day's count of new tickets.
type Opened struct {
	Total  int
	Urgent int
}

// OpenedOn reads the count of a day (2006-01-02, in the app's time zone).
func OpenedOn(ctx context.Context, day string) (Opened, error) {
	var o Opened
	repo, err := foundation.FromContext(ctx).Cache().Repository()
	if err != nil {
		return o, err
	}
	for _, p := range enums.Priorities {
		n, _, err := cache.Get[int](ctx, repo, openedKey(ctx, day, p))
		if err != nil {
			return o, err
		}
		o.Total += n
		if p == enums.PriorityUrgent {
			o.Urgent = n
		}
	}
	return o, nil
}
