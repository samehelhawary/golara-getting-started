package models

import (
	"context"

	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/database/strata"

	"helpdesk/app/enums"
)

// TicketObserver writes the history of a ticket: a TicketEvent for each
// change that people care about. It is registered at boot, in the
// AppServiceProvider.
type TicketObserver struct{}

// Created writes the first line, at the time the ticket came in.
func (TicketObserver) Created(ctx context.Context, ticket *Ticket) error {
	return record(ctx, ticket, "opened", "", "")
}

// Updated writes a line for each watched column that changed. The model
// still knows its original values here.
func (TicketObserver) Updated(ctx context.Context, ticket *Ticket) error {
	before := strata.Original(ticket)
	if strata.IsDirty(ticket, TicketColStatus) {
		from := enums.Status(asString(before[TicketColStatus]))
		if err := record(ctx, ticket, "status", from.Label(), ticket.Status.Label()); err != nil {
			return err
		}
	}
	if strata.IsDirty(ticket, TicketColPriority) {
		from := enums.Priority(asString(before[TicketColPriority]))
		if err := record(ctx, ticket, "priority", from.Label(), ticket.Priority.Label()); err != nil {
			return err
		}
	}
	if strata.IsDirty(ticket, TicketColAgentID) {
		from, err := agentName(ctx, before[TicketColAgentID])
		if err != nil {
			return err
		}
		to, err := agentName(ctx, ticket.AgentID)
		if err != nil {
			return err
		}
		return record(ctx, ticket, "agent", from, to)
	}
	return nil
}

// Trashed writes a line when the ticket goes to the bin. A force delete
// removes the history with the ticket, so it needs no line.
func (TicketObserver) Trashed(ctx context.Context, ticket *Ticket) error {
	return record(ctx, ticket, "bin", "", "")
}

// Restored writes a line when the ticket comes back.
func (TicketObserver) Restored(ctx context.Context, ticket *Ticket) error {
	return record(ctx, ticket, "restored", "", "")
}

// record saves one line, by whoever is signed in.
func record(ctx context.Context, ticket *Ticket, what, from, to string) error {
	e := &TicketEvent{TicketID: ticket.ID, What: what}
	if what == "opened" {
		e.CreatedAt = ticket.CreatedAt
	}
	if from != "" {
		e.From = &from
	}
	if to != "" {
		e.To = &to
	}
	if u, _ := auth.CurrentUser(ctx); u != nil {
		if user, ok := u.(*User); ok {
			e.UserID = &user.ID
		}
	}
	return strata.Save(ctx, e)
}

// agentName is the name of the agent with this id, or "" for nobody.
func agentName(ctx context.Context, id any) (string, error) {
	switch v := id.(type) {
	case *int64:
		if v == nil {
			return "", nil
		}
		id = *v
	case nil:
		return "", nil
	}
	u, err := strata.FindOrFail[*User](ctx, id)
	if err != nil {
		return "", err
	}
	return u.Name, nil
}

func asString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case enums.Status:
		return string(x)
	case enums.Priority:
		return string(x)
	}
	return ""
}
