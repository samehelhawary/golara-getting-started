// Package webhooks is what Porter tells other programs (episode 62): a
// signed POST when a ticket arrives or is solved. The payload's JSON
// Schema is generated from these structs (golara gen schemas
// app/webhooks) and published at /webhooks/schema.json, so a receiver
// knows what to expect.
package webhooks

import "time"

// TicketEvent is one webhook: something happened to a ticket.
//
//golara:schema
type TicketEvent struct {
	// The delivery's own id. A retry sends the same id again, so a
	// receiver can handle each delivery once.
	ID string `json:"id" jsonschema:"format=uuid"`
	// What happened.
	Event string `json:"event" jsonschema:"enum=ticket.opened|ticket.solved"`
	// When it happened.
	OccurredAt time.Time `json:"occurred_at"`
	// The ticket, as it was then.
	Ticket Ticket `json:"ticket"`
}

// Ticket is a ticket in a webhook: what another program needs, not the
// team's notes.
//
//golara:schema
type Ticket struct {
	// The ticket number.
	ID int64 `json:"id" jsonschema:"min=1"`
	// In the customer's words.
	Subject  string `json:"subject" jsonschema:"max=120"`
	Status   string `json:"status" jsonschema:"enum=new|open|waiting|solved"`
	Priority string `json:"priority" jsonschema:"enum=urgent|high|normal|low"`
	// Who asked.
	CustomerEmail string `json:"customer_email" jsonschema:"format=email"`
	// When it was solved; null until then.
	SolvedAt *time.Time `json:"solved_at"`
	// The ticket's page, for the team.
	URL string `json:"url" jsonschema:"format=uri"`
}
