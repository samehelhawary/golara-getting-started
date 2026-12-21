// Package lang is the languages of the customer pages (episode 67): English
// and Arabic, from the lang directory.
package lang

import (
	"context"
	"slices"
	"time"

	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/http/middleware"
	"github.com/samehelhawary/golara-framework/support/number"
	"github.com/samehelhawary/golara-framework/translation"
)

// Supported are the languages the pages are written in; the first is the
// default.
var Supported = []string{"en", "ar"}

// Cookie is the cookie that keeps the language a customer chose.
const Cookie = "lang"

// SetLocale chooses the language of each request: the one the customer
// chose, else the best match of the browser's Accept-Language header.
var SetLocale = middleware.SetLocale(middleware.LocaleOptions{
	Supported: Supported,
	Resolve: func(c *http.Ctx) string {
		lang, _ := c.Cookie(Cookie)
		return lang
	},
})

// Of is the language of ctx.
func Of(ctx context.Context) string {
	if l, ok := translation.LocaleFrom(ctx); ok && slices.Contains(Supported, l) {
		return l
	}
	return Supported[0]
}

// Dir is the direction the language is read in: "rtl" for Arabic.
func Dir(ctx context.Context) string {
	if Of(ctx) == "ar" {
		return "rtl"
	}
	return "ltr"
}

// Number writes n in the language's digits: ١٢ in Arabic.
func Number(ctx context.Context, n int) string {
	return number.Format(n, number.Locale(Of(ctx)))
}

// Day is a day and a time, such as "Mon 21 Dec, 15:00", in the language.
// Go writes the names of days and months in English: these come from
// lang/{locale}/dates.json.
func Day(ctx context.Context, t time.Time) string {
	minutes := Number(ctx, t.Minute())
	if t.Minute() < 10 {
		minutes = Number(ctx, 0) + minutes
	}
	return translation.T(ctx, "dates.day", translation.Args{
		"weekday": translation.T(ctx, "dates.weekdays."+t.Format("Mon")),
		"date":    Number(ctx, t.Day()),
		"month":   translation.T(ctx, "dates.months."+t.Format("Jan")),
		"time":    Number(ctx, t.Hour()) + ":" + minutes,
	})
}

// Promise is how long an answer takes, such as "2 hours" or "1 working
// day", in the language: desk.Promise, with Arabic's plural forms. A
// working day is day hours long.
func Promise(ctx context.Context, hours, day int) string {
	choice := func(key string, n int) string {
		return translation.Choice(ctx, key, n, translation.Args{"n": Number(ctx, n)})
	}
	switch {
	case hours < day || day <= 0:
		return choice("tickets.hours", hours)
	case hours%day == 0:
		return choice("tickets.working_days", hours/day)
	default:
		return choice("tickets.working_hours", hours)
	}
}
