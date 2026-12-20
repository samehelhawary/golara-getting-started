package controllers

import (
	"fmt"
	"strconv"
	"time"

	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"

	"helpdesk/app/deadline"
	"helpdesk/app/example"
	"helpdesk/resources/views"
)

// TicketController shows the tickets and takes new ones.
type TicketController struct{ Controller }

// Index shows all tickets: GET /tickets.
func (TicketController) Index(c *http.Ctx) error {
	first := routing.URLFor(c).MustRoute("tickets.show", 1048)
	return c.String(200, "All tickets. The first one: "+first)
}

// Create shows the form for a new ticket: GET /tickets/create.
func (TicketController) Create(c *http.Ctx) error {
	return http.RenderView(c, 200, views.TicketsCreate, views.TicketsCreateData{
		Subject: c.Query("subject"),
	})
}

// Store takes what the form sends: POST /tickets.
func (TicketController) Store(c *http.Ctx) error {
	ticket := deadline.Ticket{
		Subject:  c.InputString("subject"),
		Priority: c.InputString("priority", "normal"),
		Created:  time.Now(),
	}
	if err := deadline.Default.SetDue(&ticket); err != nil {
		return c.String(422, err.Error())
	}

	if c.ExpectsJSON() {
		return c.JSON(201, map[string]any{"subject": ticket.Subject, "due": ticket.Due})
	}
	return c.String(201, fmt.Sprintf("We got your ticket %q.\nYou wrote: %s\nWe answer by %s.",
		ticket.Subject, c.InputString("message"), ticket.Due.Format("Mon 2 Jan 15:04")))
}

// Show shows one ticket: GET /tickets/1048.
func (TicketController) Show(c *http.Ctx) error {
	number, err := strconv.Atoi(c.Param("ticket"))
	ticket, found := example.Find(number)
	if err != nil || !found {
		return c.String(404, "There is no ticket "+c.Param("ticket")+".")
	}
	if c.ExpectsJSON() {
		return c.JSON(200, ticket)
	}
	return c.String(200, fmt.Sprintf("Ticket %d\n%s\nfrom %s", ticket.Number, ticket.Subject, ticket.Customer))
}
