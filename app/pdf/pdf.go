// Package pdf prints tickets as PDFs, with weasyprint (episode 50).
package pdf

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/process"
	"github.com/samehelhawary/golara-framework/view"

	"helpdesk/app/models"
	"helpdesk/resources/views"
)

// Timeout is how long weasyprint may take for one ticket.
const Timeout = 30 * time.Second

// HTML renders the ticket's print view: the HTML weasyprint reads.
// It loads what the view shows.
func HTML(ctx context.Context, ticket *models.Ticket) (string, error) {
	err := strata.Load(ctx, ticket, models.TicketRel.Customer, models.TicketRel.Agent,
		models.TicketRel.Replies.Constrain(func(q *strata.Q[*models.Reply]) { q.OrderBy(models.ReplyColID) }).
			With(models.ReplyRel.User, models.ReplyRel.Attachments))
	if err != nil {
		return "", err
	}
	return view.RenderString(ctx, "tickets.print", views.TicketsPrintData{Ticket: ticket})
}

// Command is weasyprint reading the HTML on its standard input and
// writing the PDF to its standard output ("-" for both). It has no
// network: the print view carries its own styles.
func Command(html string) *process.Pending {
	return process.Command("weasyprint", "--quiet", "-", "-").Input(html).Timeout(Timeout)
}

// Printer prints tickets as PDFs (episode 66). The container gives the
// app Weasyprint; a test can give it a fake in one line.
type Printer interface {
	Ticket(ctx context.Context, ticket *models.Ticket) ([]byte, error)
}

// Weasyprint is the Printer that runs weasyprint.
//
//golara:singleton iface=Printer
//golara:inject
type Weasyprint struct{}

// Ticket prints a ticket as a PDF with weasyprint.
func (Weasyprint) Ticket(ctx context.Context, ticket *models.Ticket) ([]byte, error) {
	html, err := HTML(ctx, ticket)
	if err != nil {
		return nil, err
	}
	res, err := Command(html).Run(ctx)
	if err != nil {
		return nil, err // it didn't start, or took too long
	}
	if err := res.Throw(); err != nil {
		return nil, err // weasyprint said no: the error has its message
	}
	return []byte(res.Output()), nil
}
