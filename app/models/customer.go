package models

import (
	"github.com/samehelhawary/golara-framework/database/strata"
)

// Customer is somebody who writes to the shop.
//
//golara:model
type Customer struct {
	strata.IDModel
	Name  string  `db:"name" fillable:""`
	Email string  `db:"email" fillable:""`
	Phone *string `db:"phone" fillable:""`

	Tickets  []*Ticket  `rel:"hasMany"`
	Comments []*Comment `rel:"morphMany,name=commentable"`
}
