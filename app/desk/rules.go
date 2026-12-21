package desk

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/cache"
	"github.com/samehelhawary/golara-framework/container"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/foundation"

	"helpdesk/app/deadline"
	"helpdesk/app/models"
)

// policyKey is where the deadline rules are remembered.
const policyKey = "desk:policy"

// Rulebook keeps the shop's deadline rules as managers set them (episode
// 64) in the cache, and reads them from the database when the cache
// doesn't have them. The app and the worker share the cache, so both see a
// change at once. The container builds one (episode 66).
//
//golara:singleton
//golara:inject
type Rulebook struct {
	Cache *cache.Manager `inject:""`
}

// Policy is the rules, from the cache or the database.
func (b *Rulebook) Policy(ctx context.Context) (deadline.Policy, error) {
	repo, err := b.Cache.Repository()
	if err != nil {
		return deadline.Policy{}, err
	}
	return cache.RememberForever(ctx, repo, policyKey, loadPolicy)
}

// Forget makes the next Policy read the rules again: a manager changed
// them.
func (b *Rulebook) Forget(ctx context.Context) error {
	repo, err := b.Cache.Repository()
	if err != nil {
		return err
	}
	_, err = repo.Forget(ctx, policyKey)
	return err
}

// Policy is the container's Rulebook's rules.
func Policy(ctx context.Context) (deadline.Policy, error) {
	return must(container.Make[*Rulebook](foundation.FromContext(ctx).Container())).Policy(ctx)
}

// ForgetPolicy forgets the container's Rulebook's rules.
func ForgetPolicy(ctx context.Context) error {
	return must(container.Make[*Rulebook](foundation.FromContext(ctx).Container())).Forget(ctx)
}

// must is for the services the container built when the app started: it
// can't fail to give them (it is sealed then), so an error is a bug.
func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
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
