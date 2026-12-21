package auth

import (
	gauth "github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/validation"
	"github.com/samehelhawary/golara-framework/validation/rule"

	"helpdesk/app/enums"
	"helpdesk/app/models"
	"helpdesk/resources/views"
)

// RegisteredUserController registers new users.
type RegisteredUserController struct{}

// Create displays the registration view.
func (RegisteredUserController) Create(c *http.Ctx) error {
	return http.RenderView(c, 200, views.AuthRegister, views.AuthRegisterData{})
}

// Store handles an incoming registration request.
func (RegisteredUserController) Store(c *http.Ctx) error {
	data, err := validation.ValidateRequest(c, validation.Rules{
		"name":     "required|string|max:255",
		"email":    "required|string|lowercase|email|max:255|unique:users,email",
		"password": []any{"required", "confirmed", rule.PasswordDefault()},
	})
	if err != nil {
		return err
	}
	hash, err := app(c).Hash().Make(data["password"].(string))
	if err != nil {
		return err
	}
	u := &models.User{
		Name:     data["name"].(string),
		Email:    data["email"].(string),
		Password: hash,
		Role:     enums.RoleCustomer, // always: the form can't choose a role
	}
	if err := strata.Create(c, u); err != nil {
		return err
	}
	// Registered sends the email verification notice.
	if err := gauth.Fire(c, app(c).Events(), gauth.Registered{User: u}); err != nil {
		return err
	}
	guard, err := gauth.Stateful(c, "web")
	if err != nil {
		return err
	}
	if err := guard.Login(u, false); err != nil {
		return err
	}
	// First the address: the page says to open the link in the mail.
	return routing.Redirect(c).Route("verification.notice").Send()
}
