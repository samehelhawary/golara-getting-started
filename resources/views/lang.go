package views

import (
	"time"

	"github.com/samehelhawary/golara-framework/katana"

	"helpdesk/app/enums"
	"helpdesk/app/lang"
	"helpdesk/app/models"
)

// The customer pages in English and Arabic (episode 67).

// pageLang is the page's language, for <html lang>.
func pageLang(w *katana.Writer) string { return lang.Of(w.Context()) }

// pageDir is the direction it is read in, for <html dir>: "rtl" in Arabic.
func pageDir(w *katana.Writer) string { return lang.Dir(w.Context()) }

// otherLang is the language the switch in the header offers.
func otherLang(w *katana.Writer) string {
	if lang.Of(w.Context()) == "ar" {
		return "en"
	}
	return "ar"
}

// otherLangName is that language's name for itself.
func otherLangName(w *katana.Writer) string {
	if otherLang(w) == "ar" {
		return "العربية"
	}
	return "English"
}

// num writes n in the page's digits.
func num(w *katana.Writer, n int) string { return lang.Number(w.Context(), n) }

// day writes a day and a time in the page's language.
func day(w *katana.Writer, t time.Time) string { return lang.Day(w.Context(), t) }

// openTickets counts the tickets not solved yet.
func openTickets(tickets []*models.Ticket) int {
	n := 0
	for _, t := range tickets {
		if t.Status != enums.StatusSolved {
			n++
		}
	}
	return n
}

// otherLangShort is its short name, for a phone's header.
func otherLangShort(w *katana.Writer) string {
	if otherLang(w) == "ar" {
		return "ع"
	}
	return "EN"
}
