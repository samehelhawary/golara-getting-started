package models

import (
	"github.com/samehelhawary/golara-framework/database/strata"
)

// DayReport is one day of one shop, in the reporting database (episode
// 69): how many tickets came in, and how many were solved. reports:days
// writes them every night, and the managers' dashboard reads them, so its
// chart no longer counts four weeks of tickets on every visit.
//
//golara:model connection=reporting
type DayReport struct {
	strata.IDModel
	ShopID int64  `db:"shop_id"`
	Day    string `db:"day"` // 2026-12-21
	Opened int    `db:"opened"`
	Solved int    `db:"solved"`
}
