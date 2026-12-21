package desk

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/cache"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/foundation"

	"helpdesk/app/deadline"
	"helpdesk/app/models"
)

// policyKey is where the deadline rules are remembered.
const policyKey = "desk:policy"

// Policy is the shop's deadline rules as managers set them (episode 64),
// from the cache, or from the database when the cache doesn't have them.
// The app and the worker share the cache, so both see a change at once.
func Policy(ctx context.Context) (deadline.Policy, error) {
	repo, err := foundation.FromContext(ctx).Cache().Repository()
	if err != nil {
		return deadline.Policy{}, err
	}
	return cache.RememberForever(ctx, repo, policyKey, loadPolicy)
}

// ForgetPolicy makes the next Policy read the rules again: a manager
// changed them.
func ForgetPolicy(ctx context.Context) error {
	repo, err := foundation.FromContext(ctx).Cache().Repository()
	if err != nil {
		return err
	}
	_, err = repo.Forget(ctx, policyKey)
	return err
}

// Rules are the rules' row; there is always one, from the migration.
func Rules(ctx context.Context) (*models.DeskRules, error) {
	return strata.Query[*models.DeskRules](ctx).OrderBy(models.DeskRulesColID).FirstOrFail(ctx)
}

func loadPolicy(ctx context.Context) (deadline.Policy, error) {
	r, err := Rules(ctx)
	if err != nil {
		return deadline.Policy{}, err
	}
	holidays, err := strata.Query[*models.Holiday](ctx).Get(ctx)
	if err != nil {
		return deadline.Policy{}, err
	}
	p := deadline.Policy{
		Urgent: r.Urgent, High: r.High, Normal: r.Normal, Low: r.Low,
		Opens: r.Opens, Closes: r.Closes,
		Weekend:  deadline.Default.Weekend,
		Holidays: map[string]string{},
	}
	for _, h := range holidays {
		p.Holidays[h.Date.Format(time.DateOnly)] = h.Name
	}
	return p, nil
}
