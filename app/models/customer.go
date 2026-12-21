package models

import (
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/mail"

	"helpdesk/app/casts"
)

// Customer is somebody who writes to the shop.
//
//golara:model
type Customer struct {
	strata.IDModel
	Name  string       `db:"name" fillable:""`
	Email string       `db:"email" fillable:""`
	Phone *casts.Phone `db:"phone" fillable:""` // nil: no number (NULL)
	// UserID is the customer's account; nil until they confirm their
	// address.
	UserID *int64 `db:"user_id"`
	// From the company directory (episode 61); nil until it answered,
	// and when it doesn't know the address.
	Company    *string    `db:"company"`
	TimeZone   *string    `db:"time_zone"`
	LookedUpAt *time.Time `db:"looked_up_at"`

	User *User `rel:"belongsTo"`

	Tickets  []*Ticket  `rel:"hasMany"`
	Comments []*Comment `rel:"morphMany,name=commentable"`
}

// SetPhone is a mutator: it takes the number as people type it, and an
// empty one means no number.
func (c *Customer) SetPhone(typed string) {
	if p := casts.ParsePhone(typed); p.Number != "" {
		c.Phone = &p
		return
	}
	c.Phone = nil
}

// MailAddress is where mail.To(customer) sends mail.
func (c *Customer) MailAddress() mail.Address { return mail.Addr(c.Email, c.Name) }
