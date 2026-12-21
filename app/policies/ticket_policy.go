// Package policies holds the application's policies: who may do what with
// a model. Run "golara gen policies" after changing their methods.
package policies

import (
	"context"

	"github.com/samehelhawary/golara-framework/auth/gate"
	"github.com/samehelhawary/golara-framework/database/strata"

	models "helpdesk/app/models"
)

// TicketPolicy authorizes actions on models.Ticket. Run
// "golara gen policies" after changing its methods.
type TicketPolicy struct{}

// Before lets agents and admins do everything with tickets; for customers
// the methods below decide.
func (TicketPolicy) Before(ctx context.Context, user *models.User, ability string) gate.Response {
	if user.IsStaff() {
		return gate.Allow()
	}
	return gate.Abstain()
}

// ViewAny is the desk: only for the team.
func (TicketPolicy) ViewAny(ctx context.Context, user *models.User) bool {
	return false
}

// View lets a customer read their own tickets: those of the customer their
// account belongs to.
func (TicketPolicy) View(ctx context.Context, user *models.User, ticket *models.Ticket) (bool, error) {
	return strata.Query[*models.Customer](ctx).
		Where(models.CustomerColID, ticket.CustomerID).
		Where(models.CustomerColUserID, user.ID).
		Exists(ctx)
}

// Update changes a ticket: only for the team.
func (TicketPolicy) Update(ctx context.Context, user *models.User, ticket *models.Ticket) bool {
	return false
}

// Delete moves a ticket to the bin: only for the team.
func (TicketPolicy) Delete(ctx context.Context, user *models.User, ticket *models.Ticket) bool {
	return false
}

// Restore takes a ticket out of the bin: only for the team.
func (TicketPolicy) Restore(ctx context.Context, user *models.User, ticket *models.Ticket) bool {
	return false
}
