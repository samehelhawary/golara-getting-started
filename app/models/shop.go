package models

import (
	"github.com/samehelhawary/golara-framework/database/strata"
)

// Shop is one of the shops the desk serves (episode 69): Northlight
// Bikes and Harbour Cycles. Its host is the first part of the address
// its customers use, as harbour in harbour.localhost.
//
//golara:model
type Shop struct {
	strata.IDModel
	Name string `db:"name"`
	Host string `db:"host"`
}
