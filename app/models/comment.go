package models

import (
	"github.com/samehelhawary/golara-framework/database/strata"
)

// Comment is an internal note of the team, on a ticket or on a customer.
// The customer never sees it.
//
//golara:model
type Comment struct {
	strata.IDModel
	CommentableType string `db:"commentable_type"` // "ticket" or "customer"
	CommentableID   int64  `db:"commentable_id"`
	UserID          *int64 `db:"user_id"`
	Body            string `db:"body" fillable:""`

	Commentable *strata.Morph `rel:"morphTo"`
	User        *User         `rel:"belongsTo"`
}

// AuthorName is who wrote the note, or "Team" until people sign in.
func (c *Comment) AuthorName() string {
	if c.User == nil {
		return "Team"
	}
	return c.User.Name
}
