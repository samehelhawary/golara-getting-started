package views

import (
	"fmt"

	"github.com/samehelhawary/golara-framework/support/number"

	"helpdesk/app/desk"
)

// importLabel says how far an import is; resources/js/app.js says the
// same while the page watches it.
func importLabel(s desk.ImportStatus) string {
	switch {
	case s.Stopped:
		return fmt.Sprintf("Stopped after %s of %s customers", number.Format(s.Saved), number.Format(s.Rows))
	case s.Finished && s.Failed > 0:
		return fmt.Sprintf("Done, but %d part(s) failed: %s of %s customers saved", s.Failed, number.Format(s.Saved), number.Format(s.Rows))
	case s.Finished && s.Skipped > 0:
		return fmt.Sprintf("Done: %s customers saved, %s rows left out", number.Format(s.Saved), number.Format(s.Skipped))
	case s.Finished:
		return fmt.Sprintf("Done: %s customers saved", number.Format(s.Saved))
	default:
		return fmt.Sprintf("%s of %s customers", number.Format(s.Saved+s.Skipped), number.Format(s.Rows))
	}
}

// importBar is the colour of an import's bar.
func importBar(s desk.ImportStatus) string {
	switch {
	case s.Stopped:
		return "bg-soon"
	case s.Failed > 0:
		return "bg-late"
	default:
		return "bg-go"
	}
}
