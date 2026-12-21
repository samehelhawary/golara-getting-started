package controllers

import (
	"strconv"

	"fmt"
	"strings"

	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/auth/gate"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/support/chrono"
	"github.com/samehelhawary/golara-framework/validation"

	"helpdesk/app/desk"
	"helpdesk/app/enums"
	"helpdesk/app/http/requests"
	"helpdesk/app/models"
	"helpdesk/resources/views"
)

// TicketController shows the tickets and takes new ones.
type TicketController struct{ Controller }

// Index shows the desk: GET /tickets. The search, the status, the late
// filter and the page all live in the address, so a page can be shared.
func (TicketController) Index(c *http.Ctx) error {
	now := chrono.Now(c)
	numbers, err := desk.CachedNumbers(c, now)
	if err != nil {
		return err
	}
	filter := desk.Filter{
		Search: strings.TrimSpace(c.Query("q")),
		Status: c.Query("status"),
		Late:   c.Query("late") != "",
	}
	// Soonest deadline first; the id makes the order unique, which cursor
	// pagination needs.
	tickets := strata.Query[*models.Ticket](c).
		Scope(filter.Scope(now)).
		With(models.TicketRel.Customer, models.TicketRel.Agent).
		OrderBy(models.TicketColDueAt).
		OrderBy(models.TicketColID)

	if c.ExpectsJSON() {
		// Programs read the tickets with a cursor: no count, and nothing is
		// skipped or read twice while tickets come in.
		page, err := tickets.CursorPaginate(c, 50, nil)
		if err != nil {
			return err
		}
		return c.JSON(200, page.WithQueryString())
	}

	page, err := tickets.Paginate(c, desk.PerPage, 0) // the page comes from ?page=
	if err != nil {
		return err
	}
	page.WithQueryString() // the links keep the search and the filters
	data := views.TicketsIndexData{Page: page, Numbers: numbers, Filter: filter}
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
	// The ticket works out its own deadline from its priority.
	ticket, err := desk.OpenTicket(c, desk.NewTicket{Email: req.Email, Subject: req.Subject, Message: req.Message, Priority: req.Priority})
	if err != nil {
		return err
	}
	// The photos and PDFs go with the first message.
	if _, err := desk.Attach(c, ticket, ticket.Replies[0], c.FormFiles("files")); err != nil {
		return err
	}

	// The mail and the chat room listen to events.TicketOpened, which
	// OpenTicket dispatched. A signed link is how a guest finds the ticket
	// again without signing in: the page shows it too. Changing anything
	// in it, even the number, breaks it.
	link, err := desk.FollowLink(c, ticket.ID)
	if err != nil {
		return err
	}
	due := desk.DueText(ticket)

	if c.ExpectsJSON() {
		return c.JSON(201, map[string]any{"number": ticket.ID, "subject": ticket.Subject, "due": ticket.DueAt})
	}

	c.Session().Forget("draft")
	c.SetCookie(http.NewCookie("priority", string(ticket.Priority), 60*24*365))
	if !auth.Check(c) {
		c.Session().Flash("ticket_link", link)
	}
	// Send the browser on, so a reload doesn't send the ticket again.
	return routing.Redirect(c).Route("tickets.create").
		With("status", fmt.Sprintf("We got your ticket %d, %q. We answer by %s.", ticket.ID, ticket.Subject, due)).
		Send()
}

// Follow shows a ticket to whoever has its signed link, without signing
// in: GET /tickets/1048/follow?expires=...&signature=... The "signed"
// middleware checked the link. The files get links of their own, which
// work for five minutes.
func (TicketController) Follow(c *http.Ctx) error {
	ticket, _ := routebind.Get[*models.Ticket](c, "ticket")
	err := strata.Load(c, ticket, models.TicketRel.Customer.With(models.CustomerRel.User),
		models.TicketRel.Replies.Constrain(func(q *strata.Q[*models.Reply]) { q.OrderBy(models.ReplyColID) }).
			With(models.ReplyRel.User, models.ReplyRel.Attachments))
	if err != nil {
		return err
	}
	for _, reply := range ticket.Replies {
		for _, a := range reply.Attachments {
			if a.Link, err = desk.FileLink(c, a); err != nil {
				return err
			}
		}
	}
	return http.RenderView(c, 200, views.TicketsMine, views.TicketsMineData{Ticket: ticket, Guest: true})
}

// Show shows one ticket: GET /tickets/1048. Route model binding found the
// ticket already (or answered 404); Show loads what the page needs.
func (TicketController) Show(c *http.Ctx) error {
	ticket, _ := routebind.Get[*models.Ticket](c, "ticket")
	if c.Query("part") == "messages" {
		return newMessages(c, ticket)
	}
	// A customer: the "can:view,ticket" middleware let them in, but they
	// may not change it. They see their side: the conversation, no notes
	// for the team and no history.
	if gate.Denies(c, "update", ticket) {
		err := strata.Load(c, ticket, models.TicketRel.Customer.With(models.CustomerRel.User),
			models.TicketRel.Replies.Constrain(func(q *strata.Q[*models.Reply]) { q.OrderBy(models.ReplyColID) }).
				With(models.ReplyRel.User, models.ReplyRel.Attachments))
		if err != nil {
			return err
		}
		return http.RenderView(c, 200, views.TicketsMine, views.TicketsMineData{Ticket: ticket})
	}

	err := strata.Load(c, ticket,
		models.TicketRel.Customer.With(models.CustomerRel.User), models.TicketRel.Agent, models.TicketRel.Tags,
		models.TicketRel.Replies.Constrain(func(q *strata.Q[*models.Reply]) { q.OrderBy(models.ReplyColID) }).
			With(models.ReplyRel.User, models.ReplyRel.Attachments),
		models.TicketRel.History.Constrain(func(q *strata.Q[*models.TicketEvent]) { q.OrderBy(models.TicketEventColID) }).
			With(models.TicketEventRel.User),
		models.TicketRel.Comments.Constrain(func(q *strata.Q[*models.Comment]) { q.OrderBy(models.CommentColID) }).
			With(models.CommentRel.User),
		models.TicketRel.Refunds.Constrain(func(q *strata.Q[*models.Refund]) { q.OrderBy(models.RefundColID) }).
			With(models.RefundRel.Agent, models.RefundRel.Decider),
	)
	if err != nil {
		return err
	}
	if c.ExpectsJSON() {
		return c.JSON(200, ticket)
	}
	// The people a ticket can go to: the team, not the customers.
	agents, err := strata.Query[*models.User](c).
		WhereIn(models.UserColRole, []any{enums.RoleAgent, enums.RoleAdmin}).
		OrderBy(models.UserColName).Get(c)
	if err != nil {
		return err
	}
	return http.RenderView(c, 200, views.TicketsShow, views.TicketsShowData{Ticket: ticket, Agents: agents})
}

// newMessages renders only the messages after the one the page has:
// GET /tickets/1048?part=messages&after=5210. The page asks for them when
// the ticket's private channel says there is a new one, and after a lost
// connection, to catch up (episode 55). Same route, so the same policy.
func newMessages(c *http.Ctx, ticket *models.Ticket) error {
	after, _ := strconv.ParseInt(c.Query("after"), 10, 64)
	err := strata.Load(c, ticket, models.TicketRel.Customer.With(models.CustomerRel.User),
		models.TicketRel.Replies.Constrain(func(q *strata.Q[*models.Reply]) {
			q.Where(models.ReplyColID, ">", after).OrderBy(models.ReplyColID)
		}).With(models.ReplyRel.User, models.ReplyRel.Attachments))
	if err != nil {
		return err
	}
	if gate.Denies(c, "update", ticket) {
		return c.ViewFragment(200, "tickets.mine", views.TicketsMineData{Ticket: ticket}, "messages")
	}
	return c.ViewFragment(200, "tickets.show", views.TicketsShowData{Ticket: ticket}, "messages")
}

// Edit shows the form to change the subject and the priority:
// GET /tickets/1048/edit.
func (TicketController) Edit(c *http.Ctx) error {
	ticket, _ := routebind.Get[*models.Ticket](c, "ticket")
	return http.RenderView(c, 200, views.TicketsEdit, views.TicketsEditData{Ticket: ticket})
}

// Update saves the form: PUT /tickets/1048. A new priority gives the ticket
// a new deadline, counted from when it came in.
func (TicketController) Update(c *http.Ctx) error {
	ticket, _ := routebind.Get[*models.Ticket](c, "ticket")
	req, err := validation.Validated[requests.UpdateTicketRequest](c)
	if err != nil {
		return err
	}
	ticket.Subject = req.Subject
	if req.Priority != ticket.Priority {
		ticket.Priority = req.Priority
		rules, err := desk.Policy(c)
		if err != nil {
			return err
		}
		if err := ticket.ScheduleFrom(rules, ticket.CreatedAt); err != nil {
			return err
		}
	}
	if err := strata.Save(c, ticket); err != nil {
		return err
	}
	return routing.Redirect(c).Route("tickets.show", ticket.ID).With("status", "Saved.").Send()
}

// Destroy moves the ticket to the bin: DELETE /tickets/1048.
func (TicketController) Destroy(c *http.Ctx) error {
	ticket, _ := routebind.Get[*models.Ticket](c, "ticket")
	if err := strata.Delete(c, ticket); err != nil {
		return err
	}
	return routing.Redirect(c).Route("tickets.index").
		With("status", fmt.Sprintf("Ticket %d is in the bin. It stays there for %d days.", ticket.ID, models.BinDays)).Send()
}
