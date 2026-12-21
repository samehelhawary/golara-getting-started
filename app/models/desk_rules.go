package models

import (
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
)

// DeskRules are the deadline rules a manager sets (episode 64): the
// working hours to answer each priority, and when the shop is open. The
// table has one row.
//
//golara:model
type DeskRules struct {
	strata.IDModel
	Urgent    int    `db:"urgent" json:"urgent" fillable:""`
	High      int    `db:"high" json:"high" fillable:""`
	Normal    int    `db:"normal" json:"normal" fillable:""`
	Low       int    `db:"low" json:"low" fillable:""`
	Opens     int    `db:"opens" json:"opens" fillable:""`
	Closes    int    `db:"closes" json:"closes" fillable:""`
	UpdatedBy *int64 `db:"updated_by" json:"-"`

	Updater *User `rel:"belongsTo,foreignKey=updated_by" json:"-"`
}

// Holiday is a day the shop is closed: no working hours count on it.
//
//golara:model
type Holiday struct {
	strata.IDModel
	Date time.Time `db:"date" json:"date"`
	Name string    `db:"name" json:"name" fillable:""`
}
