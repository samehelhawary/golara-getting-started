package seeders

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/seed"
)

func init() { seed.Register("DatabaseSeeder", DatabaseSeeder{}) }

// DatabaseSeeder is what db:seed and migrate --seed run: the story first,
// then a busy week around it, then the second shop (episode 69).
type DatabaseSeeder struct{}

// Run calls the other seeders in order.
func (DatabaseSeeder) Run(ctx context.Context) error {
	return seed.RunnerFrom(ctx).Call(ctx, "StorySeeder", "TicketSeeder", "HistorySeeder", "HarbourSeeder", "ReportsSeeder", "SavedRepliesSeeder")
}
