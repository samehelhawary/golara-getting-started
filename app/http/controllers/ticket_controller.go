package controllers

import (
	"fmt"
	"strconv"

	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/support/chrono"
	"github.com/samehelhawary/golara-framework/validation"

	"helpdesk/app/deadline"
	"helpdesk/app/desk"
	"helpdesk/app/example"
	"helpdesk/app/http/requests"
	"helpdesk/resources/views"
)

// TicketController shows the tickets and takes new ones.
type TicketController struct{ Controller }

// Index shows all tickets: GET /tickets.
func (TicketController) Index(c *http.Ctx) error {
	numbers, err := desk.CountNumbers(c.Context(), chrono.Now(c.Context()))
	if err != nil {
		return err
	}
	data := views.TicketsIndexData{Tickets: example.Tickets, Numbers: numbers}
	if c.Query("part") == "list" {
		// Only the list, for a page that updates it without a reload.
		return c.ViewFragment(200, "tickets.index", data, "list")
	}
	return http.RenderView(c, 200, views.TicketsIndex, data)
}

// Create shows the form for a new ticket: GET /tickets/create.
func (TicketController) Create(c *http.Ctx) error {
	data := views.TicketsCreateData{Priority: "normal"}
	// A draft that the customer saved before.
	if draft, ok := c.Session().Get("draft"); ok {
		fields, _ := draft.(map[string]any)
		data.Subject, _ = fields["subject"].(string)
		data.Message, _ = fields["message"].(string)
		data.Draft = true
	}
	if subject := c.Query("subject"); subject != "" {
		data.Subject = subject
	}
	// The priority this browser chose last time.
	if priority, ok := c.Cookie("priority"); ok {
		data.Priority = priority
	}
	return http.RenderView(c, 200, views.TicketsCreate, data)
}

// SaveDraft keeps what the customer wrote so far: POST /tickets/draft.
func (TicketController) SaveDraft(c *http.Ctx) error {
	draft, err := validation.Validated[requests.SaveDraftRequest](c)
	if err != nil {
		return err
	}
	c.Session().Put("draft", map[string]any{"subject": draft.Subject, "message": draft.Message})
	return routing.Redirect(c).Route("tickets.create").Send()
}

// Store takes what the form sends: POST /tickets.
func (TicketController) Store(c *http.Ctx) error {
	req, err := validation.Validated[requests.StoreTicketRequest](c)
	if err != nil {
		return err // back to the form, with the messages and what was typed
	}
	ticket := deadline.Ticket{Subject: req.Subject, Priority: req.Priority, Created: chrono.Now(c.Context())}
	if err := deadline.Default.SetDue(&ticket); err != nil {
		return err
	}
	saved, err := desk.OpenTicket(c.Context(), desk.NewTicket{
		Email: req.Email, Subject: ticket.Subject, Priority: ticket.Priority, Due: ticket.Due,
	})
	if err != nil {
		return err
	}

	if c.ExpectsJSON() {
		return c.JSON(201, map[string]any{"number": saved.ID, "subject": ticket.Subject, "due": ticket.Due})
	}

	c.Session().Forget("draft")
	c.SetCookie(http.NewCookie("priority", ticket.Priority, 60*24*365))
	// Send the browser on, so a reload doesn't send the ticket again.
	return routing.Redirect(c).Route("tickets.create").
		With("status", fmt.Sprintf("We got your ticket %d, %q. We answer by %s.", saved.ID, ticket.Subject, ticket.Due.Format("Mon 2 Jan 15:04"))).
		Send()
}

// Show shows one ticket: GET /tickets/1048.
func (TicketController) Show(c *http.Ctx) error {
	number, _ := strconv.Atoi(c.Param("ticket")) // the route allows only digits
	ticket, err := example.Find(number)
	if err != nil {
		return err
	}
	if c.ExpectsJSON() {
		return c.JSON(200, ticket)
	}
	return http.RenderView(c, 200, views.TicketsShow, views.TicketsShowData{Ticket: ticket})
}
