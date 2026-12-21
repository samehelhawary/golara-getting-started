package controllers

import (
	"errors"
	"fmt"

	"github.com/samehelhawary/golara-framework/bus"
	gerrors "github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/filesystem"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/support/number"
	"github.com/samehelhawary/golara-framework/validation"

	"helpdesk/app/desk"
	"helpdesk/app/http/requests"
	"helpdesk/app/jobs"
	"helpdesk/resources/views"
)

// CustomerImportController brings customers in from a CSV file, for
// admins: the page, the upload, and the progress of each import.
type CustomerImportController struct{}

// Create handles GET /customers/import: the form, and the latest imports.
func (CustomerImportController) Create(c *http.Ctx) error {
	batches, err := bus.From(c).Batches(c, 50, "")
	if err != nil {
		return err
	}
	var imports []desk.ImportStatus
	for _, b := range batches {
		if b.Name == jobs.ImportName && len(imports) < 5 {
			s, err := desk.StatusOf(c, b)
			if err != nil {
				return err
			}
			imports = append(imports, s)
		}
	}
	return http.RenderView(c, 200, views.CustomersImport, views.CustomersImportData{Imports: imports})
}

// Store handles POST /customers/import: the file is kept, counted, and
// imported by the worker, a part at a time.
func (CustomerImportController) Store(c *http.Ctx) error {
	if _, err := validation.Validated[requests.ImportCustomersRequest](c); err != nil {
		return err
	}
	upload, err := c.FormFile("file")
	if err != nil {
		return err
	}
	f, err := upload.Open()
	if err != nil {
		return err
	}
	rows, err := desk.CountRows(f)
	f.Close()
	switch {
	case errors.Is(err, desk.ErrColumns):
		return fileError("The first line needs the columns name and email (and phone, if you have numbers).")
	case err != nil:
		return fileError("That file can't be read as CSV: " + err.Error() + ".")
	case rows == 0:
		return fileError("There are no customers in that file, only its first line.")
	}

	disk, err := filesystem.Drive(desk.ImportDisk)
	if err != nil {
		return err
	}
	path, err := disk.PutFile(c, "imports", upload)
	if err != nil {
		return err
	}
	user, err := currentUser(c)
	if err != nil {
		return err
	}
	if _, err := jobs.StartImport(c, path, upload.ClientName(), user.Name, rows); err != nil {
		return err
	}
	status := fmt.Sprintf("Importing %s customers. Watch them come in below, or leave: the import goes on.", number.Format(rows))
	return routing.Redirect(c).Route("customers.import").With("status", status).Send()
}

// Show handles GET /customers/imports/{batch}: where an import is, as
// JSON, for the page's progress bars.
func (CustomerImportController) Show(c *http.Ctx) error {
	b, err := findImport(c)
	if err != nil || b == nil {
		return err
	}
	s, err := desk.StatusOf(c, b)
	if err != nil {
		return err
	}
	return c.JSON(200, s)
}

// Stop handles POST /customers/imports/{batch}/stop: the parts that
// haven't run yet are skipped, and then FinishImport deletes the file.
// Customers imported so far stay.
func (CustomerImportController) Stop(c *http.Ctx) error {
	b, err := findImport(c)
	if err != nil || b == nil {
		return err
	}
	if !b.Finished() && !b.Cancelled() {
		if err := b.Cancel(c, nil); err != nil {
			return err
		}
	}
	return routing.Redirect(c).Route("customers.import").With("status", "Stopped. The customers imported so far stay.").Send()
}

// findImport is the import of the route, or a 404 (then b is nil and err
// is the response).
func findImport(c *http.Ctx) (*bus.Batch, error) {
	b, err := bus.From(c).FindBatch(c, c.Param("batch"))
	if err != nil {
		return nil, err
	}
	if b == nil || b.Name != jobs.ImportName {
		return nil, gerrors.Abort(404)
	}
	return b, nil
}

// fileError sends the form back with a message under the file field.
func fileError(message string) error {
	return validation.NewError(map[string][]string{"file": {message}})
}
