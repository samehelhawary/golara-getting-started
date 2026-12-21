package views

import (
	"time"

	"github.com/samehelhawary/golara-framework/katana"
	"github.com/samehelhawary/golara-framework/notify"
	"github.com/samehelhawary/golara-framework/support/chrono"
)

// unread is how much news the signed-in user hasn't opened: the number on
// the bell. It is counted once a page, though the page shows it twice
// (the side menu, and the bar of a phone).
func unread(w *katana.Writer) int64 {
	c, u := ctxOf(w), currentUser(w)
	if c == nil || u == nil {
		return 0
	}
	if n, ok := c.Get("unread"); ok {
		return n.(int64)
	}
	n, err := notify.UnreadNotificationsOf(c, notify.ModelRoute(u)).Count(c)
	if err != nil {
		n = 0 // the page still works without its number
	}
	c.Set("unread", n)
	return n
}

// newsText reads one field of a piece of news.
func newsText(n *notify.DatabaseNotification, key string) string {
	s, _ := n.Data.V[key].(string)
	return s
}

// newsFlag reads a yes or no of the news, such as a refund's "reminder".
func newsFlag(n *notify.DatabaseNotification, key string) bool {
	v, _ := n.Data.V[key].(bool)
	return v
}

// newsLate says whether a deadline warning is about a late ticket.
func newsLate(n *notify.DatabaseNotification) bool {
	late, _ := n.Data.V["late"].(bool)
	return late
}

// newsTicket is the ticket number of a piece of news (JSON numbers are
// float64).
func newsTicket(n *notify.DatabaseNotification) int64 {
	f, _ := n.Data.V["ticket"].(float64)
	return int64(f)
}

// ago is how long ago something happened: "just now", "5 minutes ago".
func ago(w *katana.Writer, t time.Time) string {
	if chrono.Now(w.Context()).Sub(t) < time.Minute {
		return "just now"
	}
	return chrono.Humanize(w.Context(), t)
}
