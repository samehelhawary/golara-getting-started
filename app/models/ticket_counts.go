package models

import (
	"context"

	"github.com/samehelhawary/golara-framework/cache"
	"github.com/samehelhawary/golara-framework/foundation"
)

// TicketCountsTag is the cache tag of the numbers counted from the
// tickets, such as the desk's Open, Late and Solved today (episode 51).
const TicketCountsTag = "ticket-counts"

// TicketCounts is the cache, tagged for the numbers counted from the
// tickets.
func TicketCounts(ctx context.Context) (*cache.Repository, error) {
	repo, err := foundation.FromContext(ctx).Cache().Repository()
	if err != nil {
		return nil, err
	}
	return repo.Tags(TicketCountsTag)
}

// forgetCounts empties the cached numbers: a ticket changed, so they may
// be wrong now.
func forgetCounts(ctx context.Context) error {
	counts, err := TicketCounts(ctx)
	if err != nil {
		return err
	}
	return counts.Flush(ctx)
}

// Saved forgets the cached numbers after any save: a new ticket, a new
// status, a new deadline.
func (TicketObserver) Saved(ctx context.Context, ticket *Ticket) error { return forgetCounts(ctx) }

// Deleted forgets them after a ticket goes to the bin or away for good.
func (TicketObserver) Deleted(ctx context.Context, ticket *Ticket) error { return forgetCounts(ctx) }
