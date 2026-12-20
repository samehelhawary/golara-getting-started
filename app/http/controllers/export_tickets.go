package controllers

import (
	"encoding/csv"
	"io"
	"strconv"

	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/log"

	"helpdesk/app/example"
)

// ExportTickets sends the tickets as a CSV file.
type ExportTickets struct{ Controller }

// Handle handles GET /tickets/export.
func (ExportTickets) Handle(c *http.Ctx) error {
	rows := min(c.Integer("rows", len(example.Tickets)), 1_000_000)

	c.AfterResponse(func(c *http.Ctx) {
		log.Info(c, "tickets exported", "rows", rows)
	})

	c.SetHeader("Content-Disposition", http.ContentDisposition("attachment", "tickets.csv"))
	return c.Stream(200, "text/csv; charset=utf-8", func(w io.Writer) error {
		out := csv.NewWriter(w)
		if err := out.Write([]string{"number", "subject", "customer", "priority", "status"}); err != nil {
			return err
		}
		for t := range example.Many(rows) {
			err := out.Write([]string{strconv.Itoa(t.Number), t.Subject, t.Customer, t.Priority, t.Status})
			if err != nil {
				return err // the visitor has gone
			}
		}
		out.Flush()
		return out.Error()
	})
}
