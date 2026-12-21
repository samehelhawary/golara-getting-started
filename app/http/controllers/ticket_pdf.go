package controllers

import (
	"context"
	"fmt"

	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/concurrency"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	"github.com/samehelhawary/golara-framework/http"

	"helpdesk/app/models"
	"helpdesk/app/pdf"
)

// TicketPDF prints a ticket as a PDF: GET /tickets/1086/pdf.
type TicketPDF struct{}

// Handle prints the ticket and sends the PDF. The container gives it the
// printer (episode 66): the route uses HandleHandler, which "golara gen di"
// wrote. That the agent printed the ticket goes into its history after
// the response: the agent doesn't wait for it.
//
//golara:inject
func (TicketPDF) Handle(c *http.Ctx, printer pdf.Printer) error {
	ticket, _ := routebind.Get[*models.Ticket](c, "ticket")
	file, err := printer.Ticket(c, ticket)
	if err != nil {
		return err
	}
	// A deferred task gets the request's context, but not what the
	// request keeps on c: copy what it needs first.
	user, _ := auth.UserAs[*models.User](c)
	ticketID, userID := ticket.ID, user.ID
	concurrency.Defer(c, func(ctx context.Context) error {
		return strata.Save(ctx, &models.TicketEvent{TicketID: ticketID, What: "pdf", UserID: &userID})
	})
	c.SetHeader("Content-Disposition", fmt.Sprintf(`inline; filename="ticket-%d.pdf"`, ticket.ID))
	return c.Blob(200, "application/pdf", file)
}
