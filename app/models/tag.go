package models

import (
	"github.com/samehelhawary/golara-framework/database/strata"
)

// Tag is a word on tickets, such as "refund" or "wheels".
//
//golara:model
type Tag struct {
	strata.IDModel
	Name string `db:"name" fillable:""`

	Tickets []*Ticket `rel:"belongsToMany"`
}
