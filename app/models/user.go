// Package models holds the application's Strata models. Run
// "golara gen models app/models" after changing a model's fields.
package models

import (
	"context"
	"time"

	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/filesystem"
	"github.com/samehelhawary/golara-framework/mail"
	"github.com/samehelhawary/golara-framework/notify"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/enums"
)

// User is an application user: the source framework's App\Models\User.
// It signs in (auth.Authenticatable), verifies its email address
// (auth.MustVerifyEmail), resets its password
// (passwords.CanResetPassword) and receives notifications by mail.
//
//golara:model
type User struct {
	strata.IDModel
	Name            string     `db:"name" fillable:""`
	Email           string     `db:"email" fillable:""`
	EmailVerifiedAt *time.Time `db:"email_verified_at"`
	Password        string     `db:"password" fillable:"" hidden:""`
	Remember        *string    `db:"remember_token" hidden:""`
	LastLoginAt     *time.Time `db:"last_login_at"`
	AvatarPath      *string    `db:"avatar_path"`      // on the public disk
	ChatWebhookURL  *string    `db:"chat_webhook_url"` // the agent's own chat room; nil: none
	// Role is not fillable: nobody gives themselves a role through a form.
	Role enums.Role `db:"role"`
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
		if u.ChatWebhookURL != nil {
			return *u.ChatWebhookURL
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
