// Package tenant keeps the desk's shops apart (episode 69): every request
// works for one shop, and its queries see only that shop's rows.
package tenant

import (
	"context"
	"errors"

	"github.com/samehelhawary/golara-framework/ctxdata"
	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/query"
	"github.com/samehelhawary/golara-framework/database/strata"
)

// Northlight is the first shop, for any address that names no other.
const Northlight int64 = 1

// ErrNoShop is the error of creating a shop's row without a shop in the
// context.
var ErrNoShop = errors.New("tenant: no shop in the context")

// With returns a context that works for the shop id. ctxdata also writes
// it in every log line, and queued jobs dispatched with it keep it.
func With(ctx context.Context, shopID int64) context.Context {
	return ctxdata.Add(ctx, "shop_id", shopID)
}

// WithShop is With, and the shop's name for the pages and the mails,
// which then need no query (queued mails get it with the context too).
func WithShop(ctx context.Context, shopID int64, name string) context.Context {
	return ctxdata.Add(With(ctx, shopID), "shop_name", name)
}

// Name is the name of the context's shop: Northlight's without one.
func Name(ctx context.Context) string {
	if name, ok := ctxdata.Value[string](ctx, "shop_name"); ok {
		return name
	}
	return "Northlight Bikes"
}

// ShopID is the shop of the context.
func ShopID(ctx context.Context) (int64, bool) {
	return ctxdata.Value[int64](ctx, "shop_id")
}

// Scope limits every query of a model with a shop_id column to the
// context's shop. Without a shop in the context it finds nothing: a job or
// a command that forgot it shows no row rather than every shop's.
func Scope[T any]() {
	strata.AddGlobalScopeContext[T]("shop", func(ctx context.Context, q *strata.Q[T]) {
		id, ok := ShopID(ctx)
		if !ok {
			q.Builder().WhereRaw("1 = 0")
			return
		}
		q.Where(q.QualifyColumn("shop_id"), id)
	})
}

// Where adds the shop to a query builder query: the scope above is for
// models, and query.Table knows nothing about it. column is the shop_id
// column, qualified when the query joins: "tickets.shop_id".
func Where(ctx context.Context, q *query.Builder, column string) *query.Builder {
	id, ok := ShopID(ctx)
	if !ok {
		return q.WhereRaw("1 = 0")
	}
	return q.Where(column, id)
}

// Each calls fn once for every shop, with a context that works for it: the
// scheduler and the commands run outside a request, so they have no shop
// until they give themselves one.
func Each(ctx context.Context, fn func(ctx context.Context, shop string) error) error {
	conn, err := database.ManagerFrom(ctx).Connection()
	if err != nil {
		return err
	}
	shops, err := query.Table(conn, "shops").OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	for _, s := range shops {
		id, _ := s.Value("id").(int64)
		name, _ := s.Value("name").(string)
		if err := fn(WithShop(ctx, id, name), name); err != nil {
			return err
		}
	}
	return nil
}
