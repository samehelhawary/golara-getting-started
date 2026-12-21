package seeders

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/seed"
	"github.com/samehelhawary/golara-framework/database/strata"

	"helpdesk/app/models"
	"helpdesk/app/tenant"
)

func init() { seed.Register("SavedRepliesSeeder", SavedRepliesSeeder{}) }

// SavedRepliesSeeder gives each shop three saved replies (episode 70).
type SavedRepliesSeeder struct{}

// savedReplies are the bodies: Katana templates, as a manager writes them.
var savedReplies = []models.SavedReply{
	{Name: "Thanks, we're on it", Body: `Hello {{ customer.first_name }},

Thanks for writing to {{ shop }} about "{{ ticket.subject }}".
@if(ticket.late)
I'm sorry you had to wait. I'm looking into it now.
@else
I'm looking into it now, and you'll hear from me by {{ ticket.due }}.
@endif

{{ agent.first_name }}`},
	{Name: "Photos, please", Body: `Hello {{ customer.first_name }},

Could you send us two photos: one of the damage, and one of the box it came in? Answer this message with them, and we'll take it from there.

Thanks,
{{ agent.first_name }}`},
	{Name: "Solved: closing", Body: `Hello {{ customer.first_name }},

I'm glad that's sorted. I'm closing ticket {{ ticket.number }} now. If anything else comes up, answer this message and it opens again.

{{ agent.first_name }}, {{ shop }}`},
}

// Run saves them for every shop.
func (SavedRepliesSeeder) Run(ctx context.Context) error {
	return tenant.Each(ctx, func(ctx context.Context, _ string) error {
		for _, r := range savedReplies {
			if err := strata.Save(ctx, &models.SavedReply{Name: r.Name, Body: r.Body}); err != nil {
				return err
			}
		}
		return nil
	})
}
