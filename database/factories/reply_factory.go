package factories

import (
	"time"

	"github.com/samehelhawary/golara-framework/database/strata/factory"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/models"
)

var customerWords = []string{
	"Any news on this? I need the bike for the weekend.",
	"Thanks, that helps. One more question though.",
	"I sent a photo of the box, did you get it?",
	"The courier says it was delivered, but it wasn't.",
	"Could you call me instead? Email is slow for me.",
}

var teamWords = []string{
	"Thanks for writing. I have checked with the workshop and will get back to you today.",
	"Sorry about that. I have sent a new one, it should arrive in two working days.",
	"Could you send us a photo of the label on the box?",
	"Your refund is on its way. Banks take three to five days to show it.",
	"Good news: the part is in stock. I have put it aside for you.",
}

// ReplyFactory makes the replies of a conversation: through Has, its
// definition reads the ticket from f.Parent, and every second reply is the
// team's, from the ticket's agent.
var ReplyFactory = factory.New(func(f *factory.F) *models.Reply {
	r := &models.Reply{Body: f.RandomString(customerWords)}
	t, ok := f.Parent.(*models.Ticket)
	if !ok {
		return r
	}
	if f.Index%2 == 1 && t.AgentID != nil {
		r.UserID, r.Body = t.AgentID, f.RandomString(teamWords)
	}
	// The conversation starts with the ticket and goes on, a while apart.
	r.CreatedAt = t.CreatedAt.Add(time.Duration(f.Index*f.IntRange(15, 90)) * time.Minute)
	if now := chrono.Now(f.Context()); r.CreatedAt.After(now) {
		r.CreatedAt = now // never in the future
	}
	r.UpdatedAt = r.CreatedAt
	return r
})
