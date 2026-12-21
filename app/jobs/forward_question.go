package jobs

import (
	"context"
	"fmt"

	"github.com/samehelhawary/golara-framework/queue"
	"github.com/samehelhawary/golara-framework/queue/phpserial"

	"helpdesk/app/desk"
	"helpdesk/app/enums"
	"helpdesk/app/tenant"
)

// Northlight's web shop is still a Laravel application (episode 78). When
// a customer asks about an order there, it queues App\Jobs\ForwardQuestion
// on the queue Porter shares with it. Until the shop moves to Go as well,
// Porter's worker runs that job: RegisterPHP reads the PHP object the shop
// serialized and makes it our ForwardQuestion.
func init() {
	queue.Register[ForwardQuestion]("jobs.ForwardQuestion")
	queue.RegisterPHP(`App\Jobs\ForwardQuestion`, func(obj *phpserial.Object) (queue.Handler, error) {
		var j ForwardQuestion
		for field, into := range map[string]*string{"email": &j.Email, "order": &j.Order, "question": &j.Question} {
			v, _ := obj.Get(field)
			s, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("App\\Jobs\\ForwardQuestion: %s is %T, not a string", field, v)
			}
			*into = s
		}
		return j, nil
	})
}

// ForwardQuestion opens a ticket for a question asked in the web shop.
type ForwardQuestion struct {
	Email    string `json:"email"`
	Order    string `json:"order"`
	Question string `json:"question"`
}

// Handle opens the ticket in Northlight's desk: the shop's job carries no
// context of ours, so it gets the shop it comes from.
func (j ForwardQuestion) Handle(ctx context.Context) error {
	ctx = tenant.With(ctx, tenant.Northlight)
	_, err := desk.OpenTicket(ctx, desk.NewTicket{
		Email:    j.Email,
		Subject:  "Order " + j.Order,
		Message:  j.Question,
		Priority: enums.PriorityNormal,
	})
	return err
}
