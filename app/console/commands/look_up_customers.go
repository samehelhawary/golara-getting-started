package commands

import (
	"context"
	"strconv"
	"time"

	"github.com/samehelhawary/golara-framework/console"
	"github.com/samehelhawary/golara-framework/database/strata"

	"helpdesk/app/desk"
	"helpdesk/app/models"
)

// LookUpCustomers asks the company directory about the customers it was
// never asked about, several requests at a time (episode 61). New
// customers are looked up when their first ticket arrives.
type LookUpCustomers struct{}

// Signature is the name, the arguments and the options of the command.
func (LookUpCustomers) Signature() string {
	return "customers:look-up" +
		" {--at-once=5 : How many requests go to the directory at the same time}"
}

// Description is what the command does, in the list of commands.
func (LookUpCustomers) Description() string {
	return "Fill in the customers' company and time zone from the company directory"
}

// Handle looks the customers up, 50 at a time.
func (LookUpCustomers) Handle(ctx context.Context, io *console.IO) error {
	atOnce, err := strconv.Atoi(io.Option("at-once"))
	if err != nil || atOnce < 1 {
		return console.Fail("at-once must be a positive number, got %q", io.Option("at-once"))
	}
	if !desk.TheDirectory(ctx).Set() {
		return console.Fail("no company directory is set: DIRECTORY_URL in .env")
	}
	started, total := time.Now(), 0
	var failed error
	// ChunkByID, not Chunk: the rows it saves leave the WhereNull.
	_, err = strata.Query[*models.Customer](ctx).WhereNull(models.CustomerColLookedUpAt).
		ChunkByID(ctx, 50, func(customers []*models.Customer, _ int) error {
			n, err := desk.FillInMany(ctx, customers, atOnce)
			total += n
			if err != nil && failed == nil {
				failed = err
			}
			return nil
		})
	if err != nil {
		return err
	}
	io.Info("Looked up " + strconv.Itoa(total) + " customers in " + time.Since(started).Round(10*time.Millisecond).String() + ", " + strconv.Itoa(atOnce) + " at once.")
	if failed != nil {
		return console.Fail("the directory didn't answer for some; run the command again later: %v", failed)
	}
	return nil
}
