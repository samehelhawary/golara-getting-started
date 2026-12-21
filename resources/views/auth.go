package views

import (
	"fmt"
	"time"

	gauth "github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/katana"

	"helpdesk/app/models"
)

// currentUser returns the signed-in user, or nil for a guest.
func currentUser(w *katana.Writer) *models.User {
	c := ctxOf(w)
	if c == nil {
		return nil
	}
	u, err := gauth.User(c)
	if err != nil {
		return nil
	}
	m, _ := u.(*models.User)
	return m
}

// userName is the signed-in user's name, for the navigation.
func userName(w *katana.Writer) string {
	if u := currentUser(w); u != nil {
		return u.Name
	}
	return ""
}

// userPhoto is the address of the signed-in user's photo; "" shows the
// initials.
func userPhoto(w *katana.Writer) string { return currentUser(w).AvatarURL() }

// isStaff reports whether the signed-in user works on the desk.
func isStaff(w *katana.Writer) bool {
	u := currentUser(w)
	return u != nil && u.IsStaff()
}

// userEmail is the signed-in user's email address, for the navigation.
func userEmail(w *katana.Writer) string {
	if u := currentUser(w); u != nil {
		return u.Email
	}
	return ""
}

// lastLogin is when the signed-in user signed in before this session,
// such as "Sun 20 Dec, 16:02"; empty the first time. The Login listener of
// the AppServiceProvider keeps it in the session.
func lastLogin(w *katana.Writer) string {
	c := ctxOf(w)
	if c == nil {
		return ""
	}
	v, _ := c.Session().Get("last_login")
	at, err := time.Parse(time.RFC3339, fmt.Sprint(v))
	if err != nil {
		return ""
	}
	return at.Format("Mon 2 Jan, 15:04")
}

// hasError reports whether field has a validation error in the error
// bag, as @error does; the profile page opens its delete dialog with it.
func hasError(w *katana.Writer, field, bag string) bool {
	_, ok := katana.ErrorMessage(w, field, bag)
	return ok
}
