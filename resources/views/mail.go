package views

import (
	"github.com/samehelhawary/golara-framework/katana"
	"github.com/samehelhawary/golara-framework/mail"

	"helpdesk/resources/mailtheme"
)

// mailLogo puts Porter's logo inside the mail being written and returns
// the "cid:" address of the copy, for an <img src>.
func mailLogo(w *katana.Writer) string {
	return mail.EmbedData(w.Context(), mailtheme.Logo, "porter.png", "image/png")
}
