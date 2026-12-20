package desk

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/query"
)

// NewTicket is what a customer sends.
type NewTicket struct {
	Email    string
	Subject  string
	Priority string
	Due      time.Time
}

// OpenTicket saves the customer, if they are new, and the ticket. Both
// happen, or neither: a ticket never loses its customer, and a failed
// ticket leaves no customer behind. It returns the ticket's number.
func OpenTicket(ctx context.Context, t NewTicket) (int64, error) {
	conn, err := database.ManagerFrom(ctx).Connection()
	if err != nil {
		return 0, err
	}
	var number int64
	err = conn.Transaction(ctx, func(ctx context.Context) error {
		customers := query.Table(conn, "customers")
		customer, found, err := customers.Clone().Where("email", t.Email).First(ctx, "id")
		if err != nil {
			return err
		}
		customerID, _ := customer.Value("id").(int64)
		if !found {
			customerID, err = customers.Clone().InsertGetID(ctx, map[string]any{
				"name": nameFrom(t.Email), "email": t.Email,
				"created_at": time.Now(), "updated_at": time.Now(),
			})
			if err != nil {
				return err
			}
		}
		number, err = query.Table(conn, "tickets").InsertGetID(ctx, map[string]any{
			"customer_id": customerID,
			"subject":     t.Subject,
			"priority":    t.Priority,
			"due_at":      t.Due,
			"created_at":  time.Now(), "updated_at": time.Now(),
		})
		return err
	})
	return number, err
}

// nameFrom guesses a name from an email address until the customer has an
// account: "ada.lovelace@example.com" becomes "ada.lovelace".
func nameFrom(email string) string {
	for i, r := range email {
		if r == '@' {
			return email[:i]
		}
	}
	return email
}
