package commands

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/samehelhawary/golara-framework/console"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/filesystem"
	"github.com/samehelhawary/golara-framework/process"

	"helpdesk/app/models"
	"helpdesk/app/pdf"
)

// PrintTickets prints tickets as PDFs into storage/app/private/pdfs (the
// local disk), several weasyprints at a time.
type PrintTickets struct{}

// Signature is the name, the arguments and the options of the command.
func (PrintTickets) Signature() string {
	return "tickets:pdf" +
		" {numbers* : The ticket numbers}" +
		" {--limit=4 : How many weasyprints run at the same time}"
}

// Description is what the command does, in the list of commands.
func (PrintTickets) Description() string {
	return "Print tickets as PDFs into storage/app/private/pdfs"
}

// Handle renders each ticket's HTML, then runs weasyprint in a pool.
func (PrintTickets) Handle(ctx context.Context, io *console.IO) error {
	limit, err := strconv.Atoi(io.Option("limit"))
	if err != nil || limit < 1 {
		return console.Fail("limit must be a positive number, got %q", io.Option("limit"))
	}
	pages := map[string]string{} // ticket number: its HTML
	for _, number := range io.ArgumentArray("numbers") {
		ticket, found, err := strata.Find[*models.Ticket](ctx, number)
		if err != nil {
			return err
		}
		if !found {
			return console.Fail("there is no ticket %s", number)
		}
		if pages[number], err = pdf.HTML(ctx, ticket); err != nil {
			return err
		}
	}

	started := time.Now()
	results, err := process.NewPool(func(p *process.Pool) {
		for number, html := range pages {
			p.As(number).Command("weasyprint", "--quiet", "-", "-").Input(html).Timeout(pdf.Timeout)
		}
	}).Limit(limit).Run(ctx)
	if err != nil {
		return err
	}
	took := time.Since(started).Round(time.Millisecond)

	disk, err := filesystem.Drive("local")
	if err != nil {
		return err
	}
	for number, res := range results.All() {
		if err := res.Throw(); err != nil {
			io.Error("Ticket " + number + ": " + err.Error())
			continue
		}
		path := "pdfs/ticket-" + number + ".pdf"
		if err := disk.PutBytes(ctx, path, []byte(res.Output())); err != nil {
			return err
		}
		io.Line(fmt.Sprintf("  %s  %s", path, kb(len(res.Output()))))
	}
	io.Components().Info(fmt.Sprintf("Printed %d tickets in %s, %d at a time.", results.Len(), took, limit))
	if results.Failed() {
		return console.Exit(1)
	}
	return nil
}

// kb is a size in kilobytes.
func kb(n int) string { return strconv.Itoa((n+1023)/1024) + " KB" }
