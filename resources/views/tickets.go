package views

import (
	"fmt"
	"hash/fnv"
	"slices"
	"strings"
	"time"

	"github.com/samehelhawary/golara-framework/auth/gate"
	"github.com/samehelhawary/golara-framework/katana"

	"helpdesk/app/enums"
	"helpdesk/app/models"
)

// deskLink is one link of the agents' menu.
type deskLink struct{ Name, Label, Route string }

// deskLinks is the agents' menu, on the left or, on a phone, at the bottom.
var deskLinks = []deskLink{
	{"tickets", "Tickets", "tickets.index"},
	{"news", "News", "notifications.index"},
	{"help", "Help centre", "home"},
}

// deskMenu is the menu of the signed-in user: admins also get the team.
func deskMenu(w *katana.Writer) []deskLink {
	if c := ctxOf(w); c != nil && gate.Allows(c, "manage-team") {
		return append(slices.Clone(deskLinks[:2]), deskLink{"team", "Team", "dashboard"}, deskLinks[2])
	}
	return deskLinks
}

// roleBadge is the look of a role on the team page.
func roleBadge(r enums.Role) string {
	if r == enums.RoleAdmin {
		return "soon"
	}
	return "ok"
}

// badgeClass is the look of a badge of this kind.
func badgeClass(kind string) string {
	base := "inline-flex h-6 items-center gap-1.5 rounded-md px-2.5 text-sm font-semibold whitespace-nowrap "
	switch kind {
	case "ok":
		return base + "bg-mint text-pine"
	case "late":
		return base + "bg-late-light text-late"
	case "soon":
		return base + "bg-soon-light text-soon"
	default:
		return base + "bg-mist"
	}
}

// left says how long until the ticket is due, or how late it is.
func left(t *models.Ticket) string {
	d := t.Left().Round(time.Minute)
	word := "left"
	if d < 0 {
		d, word = -d, "late"
	}
	h, m := int(d.Hours()), int(d.Minutes())%60
	switch {
	case h == 0:
		return fmt.Sprintf("%d min %s", m, word)
	case h >= 10 || m == 0:
		return fmt.Sprintf("%d h %s", h, word)
	default:
		return fmt.Sprintf("%d h %d min %s", h, m, word)
	}
}

// timeClass colours the time: red when late, amber within the hour.
func timeClass(t *models.Ticket) string {
	switch left := t.Left(); {
	case left < 0:
		return "late"
	case left < time.Hour:
		return "soon"
	}
	return ""
}

// initials are the first letters of a name: "Ada Lovelace" is "AL".
func initials(name string) string {
	var b strings.Builder
	for _, word := range strings.Fields(name) {
		b.WriteString(strings.ToUpper(word[:1]))
	}
	return b.String()
}

// avatarColours are pairs of a background and a text colour.
var avatarColours = [][2]string{
	{"#cfe3ff", "#123a6b"}, {"#ffdcc7", "#6b2e08"}, {"#e5d9ff", "#40217a"}, {"#ffd9e6", "#751d42"},
	{"#dcedc2", "#35510a"}, {"#cdeef0", "#0c4b50"}, {"#f5e2b0", "#5c4300"}, {"#ffd6d1", "#741f16"},
}

// avatarStyle gives each name its own colours, the same every time.
func avatarStyle(name string) string {
	h := fnv.New32a()
	h.Write([]byte(name))
	c := avatarColours[h.Sum32()%uint32(len(avatarColours))]
	return "background:" + c[0] + ";color:" + c[1]
}

// helpArticle is one answer of the help centre.
type helpArticle struct{ Slug, Title, Summary string }

// helpArticles are the answers people look for most.
var helpArticles = []helpArticle{
	{"damaged-parcel", "My parcel is damaged", "Take a photo before you unpack the rest. We replace or refund it."},
	{"returns", "Returning a bike or a part", "You have 30 days. Parts must not have been ridden."},
	{"frame-size", "Finding the right frame size", "Measure your inside leg, then use the table."},
}

// priority is one choice of the form for a new ticket.
type priority struct{ Value, Name, Time string }

// priorities are the four choices, with the time we promise.
var priorities = []priority{
	{"low", "Low", "3 working days"},
	{"normal", "Normal", "1 working day"},
	{"high", "High", "8 hours"},
	{"urgent", "Urgent", "2 hours"},
}

// author is who wrote a reply: the agent, or else the ticket's customer.
func author(t *models.Ticket, r *models.Reply) string {
	if r.User != nil {
		return r.User.Name
	}
	if t.Customer != nil {
		return t.Customer.Name
	}
	return ""
}

// authorPhoto is the photo of who wrote a reply, when they have one.
func authorPhoto(t *models.Ticket, r *models.Reply) string {
	if r.User != nil {
		return r.User.AvatarURL()
	}
	if t.Customer != nil {
		return t.Customer.User.AvatarURL()
	}
	return ""
}

// tagList is the names of a ticket's tags, for its form: "refund, wheels".
func tagList(t *models.Ticket) string {
	names := make([]string, len(t.Tags))
	for i, tag := range t.Tags {
		names[i] = tag.Name
	}
	return strings.Join(names, ", ")
}

// lateFilter is the query of the Late number's link: it shows only the
// late tickets, and a second click shows all again.
func lateFilter(on bool) string {
	if on {
		return ""
	}
	return "?late=1"
}
