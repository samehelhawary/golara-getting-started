package controllers

import (
	"errors"

	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/bus"
	"github.com/samehelhawary/golara-framework/contrib/apitokens"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/validation"

	"helpdesk/app/desk"
	"helpdesk/app/http/requests"
	"helpdesk/app/jobs"
	"helpdesk/app/models"
	"helpdesk/resources/views"
)

// ProfileController lets users edit their profile and delete their
// account.
type ProfileController struct{ Controller }

// currentUser returns the signed-in user.
func currentUser(c *http.Ctx) (*models.User, error) {
	u, ok := auth.UserAs[*models.User](c)
	if !ok || u == nil {
		return nil, errors.New("profile: no authenticated user")
	}
	return u, nil
}

// Edit displays the user's profile form.
func (ProfileController) Edit(c *http.Ctx) error {
	u, err := currentUser(c)
	if err != nil {
		return err
	}
	chat := ""
	if url := u.ChatWebhookURL.Get(); url != nil {
		chat = *url
	}
	// A customer's tokens for their own programs (episode 60).
	var tokens []*apitokens.Token
	if !u.IsStaff() {
		if tokens, err = apitokens.TokensOf(c, u); err != nil {
			return err
		}
	}
	return http.RenderView(c, 200, views.ProfileEdit, views.ProfileEditData{
		Name: u.Name, Email: u.Email, Verified: u.HasVerifiedEmail(), Photo: u.AvatarURL(), Staff: u.IsStaff(), Chat: chat,
		Tokens: tokens,
	})
}

// Update updates the user's profile information; a new address must be
// verified again.
func (ProfileController) Update(c *http.Ctx) error {
	u, err := currentUser(c)
	if err != nil {
		return err
	}
	req, err := validation.Validated[requests.ProfileUpdateRequest](c)
	if err != nil {
		return err
	}
	if req.Email != u.Email {
		u.EmailVerifiedAt = nil
	}
	u.Name, u.Email = req.Name, req.Email
	if err := strata.Save(c, u); err != nil {
		return err
	}
	return routing.Redirect(c).Route("profile.edit").With("status", "profile-updated").Send()
}

// UpdateAvatar turns the uploaded photo into the user's avatar: POST
// /profile/avatar.
func (ProfileController) UpdateAvatar(c *http.Ctx) error {
	u, err := currentUser(c)
	if err != nil {
		return err
	}
	if _, err := validation.Validated[requests.UpdateAvatarRequest](c); err != nil {
		return err
	}
	photo, err := c.FormFile("avatar")
	if err != nil {
		return err
	}
	// Keep the photo as it came, and let the worker make the avatar: the
	// page answers at once.
	kept, err := desk.KeepUpload(c, photo)
	if err != nil {
		return err
	}
	if err := bus.Dispatch(c, jobs.MakeAvatar{UserID: u.ID, Photo: kept}); err != nil {
		return err
	}
	return routing.Redirect(c).Route("profile.edit").With("status", "Thanks! Your photo shows in a moment.").Send()
}

// UpdateChat saves the agent's own chat room: PUT /profile/chat. Empty
// stops the messages.
func (ProfileController) UpdateChat(c *http.Ctx) error {
	u, err := currentUser(c)
	if err != nil {
		return err
	}
	req, err := validation.Validated[requests.UpdateChatRequest](c)
	if err != nil {
		return err
	}
	status := "News about your tickets goes to your chat room too."
	u.ChatWebhookURL = strata.NewEncrypted(&req.ChatWebhookURL)
	if req.ChatWebhookURL == "" {
		u.ChatWebhookURL, status = strata.NewEncrypted[*string](nil), "No more chat messages: your news stays in the bell and your mail."
	}
	if err := strata.Save(c, u); err != nil {
		return err
	}
	return routing.Redirect(c).Route("profile.edit").With("status", status).Send()
}

// DestroyAvatar removes the user's photo: DELETE /profile/avatar.
func (ProfileController) DestroyAvatar(c *http.Ctx) error {
	u, err := currentUser(c)
	if err != nil {
		return err
	}
	if err := desk.RemoveAvatar(c, u); err != nil {
		return err
	}
	return routing.Redirect(c).Route("profile.edit").With("status", "Your photo is removed. Your initials show instead.").Send()
}

// Destroy deletes the user's account once they confirm their password.
func (ProfileController) Destroy(c *http.Ctx) error {
	u, err := currentUser(c)
	if err != nil {
		return err
	}
	if _, err := validation.ValidateRequest(c, validation.Rules{
		"password": []any{"required", requests.CurrentPassword(c, u.Password)},
	}, validation.WithErrorBag("userDeletion")); err != nil {
		return err
	}
	guard, err := auth.Stateful(c, "web")
	if err != nil {
		return err
	}
	if err := guard.Logout(); err != nil {
		return err
	}
	if err := desk.RemoveAvatar(c, u); err != nil { // the photo goes too
		return err
	}
	if err := strata.Delete(c, u); err != nil {
		return err
	}
	if err := c.Session().Invalidate(); err != nil {
		return err
	}
	c.Session().RegenerateToken()
	return routing.Redirect(c).To("/").Send()
}
