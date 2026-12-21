package providers

import (
	"context"

	"github.com/samehelhawary/golara-framework/foundation"

	"helpdesk/app/desk"
	"helpdesk/app/pdf"
)

// DeskServiceProvider registers the help desk's own services (episode 66):
// the deadline rules, the company directory and the PDF printer. Their
// wiring is generated: "golara gen di" in app/desk and app/pdf.
type DeskServiceProvider struct{}

// Register registers services.
func (DeskServiceProvider) Register(ctx context.Context, app *foundation.App) error {
	if err := desk.RegisterDI(app.Container()); err != nil {
		return err
	}
	return pdf.RegisterDI(app.Container())
}

// Boot defines the desk's feature flags (episode 68).
func (DeskServiceProvider) Boot(ctx context.Context, app *foundation.App) error {
	desk.DefineFeatures(app.Features())
	return nil
}
