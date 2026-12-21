package jobs

import (
	"context"

	"github.com/samehelhawary/golara-framework/bus"
	"github.com/samehelhawary/golara-framework/log"
	"github.com/samehelhawary/golara-framework/queue"
	"github.com/samehelhawary/golara-framework/queue/middleware"

	"helpdesk/app/desk"
)

func init() {
	queue.Register[ImportCustomers]("jobs.ImportCustomers")
	queue.Register[FinishImport]("jobs.FinishImport")
}

// ImportName is the name of every customer import's batch.
const ImportName = "Import customers"

// StartImport imports a customer file of rows rows, kept at path on
// desk.ImportDisk: a batch of one job for each part of the file. The
// parts run side by side; the batch counts them. When every part has run,
// the batch runs FinishImport. The batch is stored before this returns,
// so the import page shows it at once.
func StartImport(ctx context.Context, path, file, by string, rows int) (*bus.Batch, error) {
	var parts []queue.Handler
	for from := 1; from <= rows; from += desk.ImportPart {
		parts = append(parts, ImportCustomers{Path: path, From: from, To: min(from+desk.ImportPart-1, rows)})
	}
	return bus.NewBatch(parts...).
		Name(ImportName).
		AllowFailures(). // one bad part doesn't stop the others
		Finally(FinishImport{Path: path}).
		WithOption("file", file).
		WithOption("by", by).
		WithOption("rows", rows).
		Dispatch(ctx)
}

// ImportCustomers saves rows From to To of an uploaded customer file.
type ImportCustomers struct {
	Path string `json:"path"`
	From int    `json:"from"`
	To   int    `json:"to"`
}

// Middleware: once the import is stopped, the parts still waiting do
// nothing.
func (ImportCustomers) Middleware() []queue.Middleware {
	return []queue.Middleware{middleware.SkipIfBatchCancelled{}}
}

// Handle reads its part of the file and saves it.
func (j ImportCustomers) Handle(ctx context.Context) error {
	rows, skipped, err := desk.ReadPart(ctx, j.Path, j.From, j.To)
	if err != nil {
		return err
	}
	saved, err := desk.SaveCustomers(ctx, rows)
	if err != nil {
		return err
	}
	log.Info(ctx, "customers imported", "from", j.From, "to", j.To, "saved", saved, "skipped", skipped)
	batch, err := bus.BatchFrom(ctx)
	if err != nil || batch == nil {
		return err
	}
	return desk.CountImport(ctx, batch.ID, int(saved), skipped)
}

// FinishImport is the batch's last step: it runs when every part has run,
// also when the import was stopped. The file isn't needed any more.
type FinishImport struct {
	Path string `json:"path"`
}

// Handle deletes the file.
func (j FinishImport) Handle(ctx context.Context) error { return desk.DropImport(ctx, j.Path) }
