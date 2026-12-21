// Package seeders holds the application's database seeders. "db:seed"
// runs DatabaseSeeder.
package seeders

import (
	"context"
	"strings"
	"time"

	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/query"
	"github.com/samehelhawary/golara-framework/database/seed"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/database/factories"
)

func init() { seed.Register("StorySeeder", StorySeeder{}) }

// StorySeeder seeds the people and tickets the course talks about: the
// team, five customers, six tickets and Ada's conversation. Tests seed
// only this one, so its numbers stay the same.
type StorySeeder struct{}

// Run seeds the team, the customers and their tickets.
func (StorySeeder) Run(ctx context.Context) error {
	agents := map[string]any{}
	// Margaret runs the team; Grace and Alan work on the desk.
	roles := map[string]string{"Grace Hopper": "agent", "Alan Turing": "agent", "Margaret Hamilton": "admin"}
	for _, name := range []string{"Grace Hopper", "Alan Turing", "Margaret Hamilton"} {
		user, err := factories.UserFactory.CreateOne(ctx, roles[name], map[string]any{"name": name, "email": emailOf(name, "northlight.test")})
		if err != nil {
			return err
		}
		agents[name] = user.ID
	}

	conn, err := database.ManagerFrom(ctx).Connection()
	if err != nil {
		return err
	}
	now := chrono.Now(ctx) // the app clock, in app.timezone
	// Numbers as people type them; the Phone cast cleans them up on reading.
	// Customers without one keep NULL.
	phones := map[string]any{"Ada Lovelace": "0031 6-12345678", "Katherine Johnson": "+44 (0)20 7946 0018"}
	customers := map[string]int64{}
	for _, name := range []string{"Ada Lovelace", "Mary Jackson", "Dorothy Vaughan", "Katherine Johnson", "Jocelyn Bell"} {
		id, err := query.Table(conn, "customers").InsertGetID(ctx, map[string]any{
			"name": name, "email": emailOf(name, "example.com"), "phone": phones[name], "created_at": now, "updated_at": now,
		})
		if err != nil {
			return err
		}
		customers[name] = id
	}

	ticket := func(subject, customer, priority, status, agent string, due time.Duration) map[string]any {
		return map[string]any{
			"subject": subject, "customer_id": customers[customer], "priority": priority, "status": status,
			"agent_id": agents[agent], "due_at": now.Add(due), "created_at": now, "updated_at": now,
		}
	}
	if err := query.Table(conn, "tickets").Insert(ctx,
		ticket("Brakes don't hold after the repair", "Mary Jackson", "urgent", "open", "Grace Hopper", -25*time.Minute),
		ticket("Refund still not on my card", "Dorothy Vaughan", "high", "open", "", -10*time.Minute),
		ticket("Front wheel arrived bent", "Ada Lovelace", "urgent", "open", "Grace Hopper", 38*time.Minute),
		ticket("Change the delivery address", "Katherine Johnson", "normal", "new", "Alan Turing", 130*time.Minute),
		ticket("Is the red frame coming back?", "Jocelyn Bell", "normal", "waiting", "Grace Hopper", 200*time.Minute),
		ticket("Which size for a 12-year-old?", "Dorothy Vaughan", "low", "new", "", 20*time.Hour),
	); err != nil {
		return err
	}

	// Ada's ticket has a conversation.
	ada, err := query.Table(conn, "tickets").Where("subject", "Front wheel arrived bent").Value(ctx, "id")
	if err != nil {
		return err
	}
	// It started with her first message, 82 minutes ago.
	if _, err := query.Table(conn, "tickets").Where("id", ada).Update(ctx, map[string]any{"created_at": now.Add(-82 * time.Minute)}); err != nil {
		return err
	}
	reply := func(agent, body string, ago time.Duration) map[string]any {
		return map[string]any{"ticket_id": ada, "user_id": agents[agent], "body": body, "created_at": now.Add(-ago), "updated_at": now.Add(-ago)}
	}
	return query.Table(conn, "replies").Insert(ctx,
		reply("", "Hi, my new Aurora 3 came today and the front wheel is bent. I wanted to ride it on Saturday. Can you help?", 82*time.Minute),
		reply("Grace Hopper", "Sorry about that, Ada. I can send a new wheel today, or give you the money back for it. Which do you prefer?", 39*time.Minute),
		reply("", "The money, please. My local shop has one in stock.", 2*time.Minute),
	)
}

// emailOf makes "grace.hopper@northlight.test" from "Grace Hopper".
func emailOf(name, domain string) string {
	return strings.ToLower(strings.ReplaceAll(name, " ", ".")) + "@" + domain
}
