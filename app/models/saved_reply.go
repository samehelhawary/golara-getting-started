package models

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/strata"

	"helpdesk/app/tenant"
)

// SavedReply is a reply a shop's managers write once, for the agents to
// use on any ticket (episode 70). Its body is a Katana template, kept as
// text and rendered at run time: "Hello {{ customer.first_name }}".
//
//golara:model
type SavedReply struct {
	strata.IDModel
	ShopID int64  `db:"shop_id"`
	Name   string `db:"name" fillable:""`
	Body   string `db:"body" fillable:""`
}

// Creating is a hook: a new saved reply belongs to the context's shop.
func (r *SavedReply) Creating(ctx context.Context) error {
	if r.ShopID != 0 {
		return nil
	}
	id, ok := tenant.ShopID(ctx)
	if !ok {
		return tenant.ErrNoShop
	}
	r.ShopID = id
	return nil
}
