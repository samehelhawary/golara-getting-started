// Package listeners holds the application's event listeners. Run
// "golara gen events" after adding one: it registers them all in
// zz_events.go.
package listeners

import (
	"context"

	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/database/strata"

	"helpdesk/app/models"
)

// LinkCustomer makes a user a customer once they confirm their address:
// the customer with that address gets the account, so the tickets they
// sent before are theirs; without one, a new customer is made.
type LinkCustomer struct{}

// Handle handles the event.
func (LinkCustomer) Handle(ctx context.Context, e auth.Verified) error {
	user, ok := e.User.(*models.User)
	if !ok {
		return nil
	}
	customer, err := strata.Query[*models.Customer](ctx).FirstOrNew(ctx,
		map[string]any{models.CustomerColEmail: user.Email},
		map[string]any{models.CustomerColName: user.Name})
	if err != nil {
		return err
	}
	customer.UserID = &user.ID
	return strata.Save(ctx, customer)
}
