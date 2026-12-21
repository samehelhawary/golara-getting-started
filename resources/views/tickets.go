package views

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/samehelhawary/golara-framework/auth/gate"
	"github.com/samehelhawary/golara-framework/katana"

	"helpdesk/app/deadline"
	"helpdesk/app/desk"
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

// deskMenu is the menu of the signed-in user: admins also get the team,
// and the managers' React pages (episode 63).
func deskMenu(w *katana.Writer) []deskLink {
	if c := ctxOf(w); c != nil && gate.Allows(c, "manage-team") {
		return append(slices.Clone(deskLinks[:2]), deskLink{"team", "Team", "dashboard"}, deskLink{"manager", "Managers", "manager.dashboard"}, deskLinks[2])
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
func initials(name string) string { return models.Initials(name) }

// avatarStyle gives each name its own colours, the same every time.
func avatarStyle(name string) string {
	bg, fg := models.AvatarColours(name)
	return "background:" + bg + ";color:" + fg
}

// Member is what the others on a ticket see of an agent who has it open
// (episode 56): the face drawn as everywhere else, by the browser.
func Member(user *models.User) map[string]any {
	return map[string]any{
		"id":       user.ID,
		"name":     user.Name,
		"initials": initials(user.Name),
		"style":    avatarStyle(user.Name),
		"photo":    user.AvatarURL(),
	}
}

// priority is one choice of the form for a new ticket.
type priority struct{ Value, Name, Time string }

// priorities are the four choices, with the time we promise: from the
// rules the managers set (episode 64).
func priorities(w *katana.Writer) []priority {
	p := deadline.Default
	if c := ctxOf(w); c != nil {
		if rules, err := desk.Policy(c.Context()); err == nil {
			p = rules
		}
	}
	day := p.Closes - p.Opens
	return []priority{
		{"low", "Low", promise(p.Low, day)},
		{"normal", "Normal", promise(p.Normal, day)},
		{"high", "High", promise(p.High, day)},
		{"urgent", "Urgent", promise(p.Urgent, day)},
	}
}

// promise says working hours the way a customer reads them: "2 hours",
// "1 working day", "3 working days", or "12 working hours".
func promise(hours, day int) string {
	switch {
	case hours == 1:
		return "1 hour"
	case hours < day || day <= 0:
		return fmt.Sprintf("%d hours", hours)
	case hours == day:
		return "1 working day"
	case hours%day == 0:
		return fmt.Sprintf("%d working days", hours/day)
	default:
		return fmt.Sprintf("%d working hours", hours)
	}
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
