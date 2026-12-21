package auth

import (
	gauth "github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"

	"helpdesk/resources/views"
)

// EmailVerificationPromptController asks users to verify their email
// address.
type EmailVerificationPromptController struct{}

// Show displays the email verification prompt.
func (EmailVerificationPromptController) Show(c *http.Ctx) error {
	u, err := user(c)
	if err != nil {
		return err
	}
	if u.HasVerifiedEmail() {
		return routing.Redirect(c).Intended(dashboard(c)).Send()
	}
	return http.RenderView(c, 200, views.AuthVerifyEmail, views.AuthVerifyEmailData{})
}

// VerifyEmailController verifies email addresses from the signed link.
type VerifyEmailController struct{}

// Verify marks the authenticated user's email address as verified, from
// the signed link in the mail.
func (VerifyEmailController) Verify(c *http.Ctx) error {
	if err := gauth.VerifyEmail(c, app(c).Auth()); err != nil {
		return err
	}
	// The address is confirmed: the LinkCustomer listener made the user a
	// customer. On to the help desk.
	return routing.Redirect(c).Route("tickets.create").
		With("status", "Thanks, your address is confirmed. You can send us a ticket any time.").Send()
}

// EmailVerificationNotificationController resends the verification
// email.
type EmailVerificationNotificationController struct{}

// Store sends a new email verification notification.
func (EmailVerificationNotificationController) Store(c *http.Ctx) error {
	u, err := user(c)
	if err != nil {
		return err
	}
	if u.HasVerifiedEmail() {
		return routing.Redirect(c).Intended(dashboard(c)).Send()
	}
	if err := gauth.SendEmailVerification(c, u); err != nil {
		return err
	}
	return routing.Redirect(c).Back().With("status", "verification-link-sent").Send()
}
