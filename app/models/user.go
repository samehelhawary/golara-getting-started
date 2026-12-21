// Package models holds the application's Strata models. Run
// "golara gen models app/models" after changing a model's fields.
package models

import (
	"context"
	"hash/fnv"
	"strings"
	"time"

	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/filesystem"
	"github.com/samehelhawary/golara-framework/mail"
	"github.com/samehelhawary/golara-framework/notify"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/enums"
	"helpdesk/app/tenant"
)

// User is an application user: the source framework's App\Models\User.
// It signs in (auth.Authenticatable), verifies its email address
// (auth.MustVerifyEmail), resets its password
// (passwords.CanResetPassword) and receives notifications by mail.
//
//golara:model
type User struct {
	strata.IDModel
	Name            string                    `db:"name" fillable:""`
	Email           string                    `db:"email" fillable:""`
	EmailVerifiedAt *time.Time                `db:"email_verified_at"`
	Password        string                    `db:"password" fillable:"" hidden:""`
	Remember        *string                   `db:"remember_token" hidden:""`
	LastLoginAt     *time.Time                `db:"last_login_at"`
	AvatarPath      *string                   `db:"avatar_path"`                // on the public disk
	ChatWebhookURL  strata.Encrypted[*string] `db:"chat_webhook_url" hidden:""` // the agent's own chat room, encrypted (episode 71); nil: none
	// Role is not fillable: nobody gives themselves a role through a form.
	Role enums.Role `db:"role"`
	// ShopID is the shop the user works for, or writes to (episode 69).
	ShopID int64 `db:"shop_id"`
}

// Creating is a hook: a new user belongs to the shop of the context
// (episode 69): customers to the shop they signed up at, agents to the
// one they work for.
func (u *User) Creating(ctx context.Context) error {
	if u.ShopID != 0 {
		return nil
	}
	id, ok := tenant.ShopID(ctx)
	if !ok {
		return tenant.ErrNoShop
	}
	u.ShopID = id
	return nil
}

// IsStaff reports whether the user works on the desk: an agent or an
// admin.
func (u *User) IsStaff() bool { return u.Role == enums.RoleAgent || u.Role == enums.RoleAdmin }

// AuthIdentifierName is the column that identifies a user.
func (u *User) AuthIdentifierName() string { return "id" }

// AuthIdentifier is the user's id.
func (u *User) AuthIdentifier() any { return u.ID }

// AuthPasswordName is the password column.
func (u *User) AuthPasswordName() string { return "password" }

// AuthPassword is the password hash.
func (u *User) AuthPassword() string { return u.Password }

// RememberToken is the "remember me" token.
func (u *User) RememberToken() string {
	if u.Remember == nil {
		return ""
	}
	return *u.Remember
}

// SetRememberToken sets the "remember me" token.
func (u *User) SetRememberToken(token string) { u.Remember = &token }

// RememberTokenName is the remember token column.
func (u *User) RememberTokenName() string { return "remember_token" }

// HasVerifiedEmail reports whether the email address is verified.
func (u *User) HasVerifiedEmail() bool { return u.EmailVerifiedAt != nil }

// MarkEmailAsVerified marks the email address verified and saves the
// user.
func (u *User) MarkEmailAsVerified(ctx context.Context) error {
	now := chrono.Now(ctx)
	u.EmailVerifiedAt = &now
	return strata.Save(ctx, u)
}

// EmailForVerification is the address to verify.
func (u *User) EmailForVerification() string { return u.Email }

// EmailForPasswordReset is the address password reset links go to.
func (u *User) EmailForPasswordReset() string { return u.Email }

// MailAddress is where mail.To(user) sends mail.
func (u *User) MailAddress() mail.Address { return mail.Addr(u.Email, u.Name) }

// RouteNotificationFor tells notifications where to find the user: mail
// goes to their address, the bell's rows are theirs by their key, and
// chat messages go to their own room, if they have one.
func (u *User) RouteNotificationFor(_ context.Context, channel string, _ notify.Notification) any {
	switch channel {
	case notify.Mail:
		return u.MailAddress()
	case notify.Database:
		return notify.ModelRoute(u)
	case "chat": // the channel of episode 43, in app/notifications/chat
		if url := u.ChatWebhookURL.Get(); url != nil {
			return *url
		}
	}
	return nil
}

var (
	_ auth.Authenticatable = (*User)(nil)
	_ auth.MustVerifyEmail = (*User)(nil)
	_ mail.Recipient       = (*User)(nil)
)

// AvatarURL is the address of the user's photo, or "" when there is none
// (the initials show instead). Photos are on the public disk, which the
// application serves at /storage.
func (u *User) AvatarURL() string {
	if u == nil || u.AvatarPath == nil {
		return ""
	}
	disk, err := filesystem.Drive("public")
	if err != nil {
		return ""
	}
	url, err := disk.URL(*u.AvatarPath)
	if err != nil {
		return ""
	}
	return url
}

// Initials are the first letters of a name's words: "MH" for Margaret
// Hamilton. A face without a photo shows them.
func Initials(name string) string {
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

// AvatarColours gives each name its own background and text colour, the
// same every time, on the Katana pages and the React ones.
func AvatarColours(name string) (bg, fg string) {
	h := fnv.New32a()
	h.Write([]byte(name))
	c := avatarColours[h.Sum32()%uint32(len(avatarColours))]
	return c[0], c[1]
}
