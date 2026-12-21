package bootstrap

import (
	"github.com/samehelhawary/golara-framework/contrib/apitokens"
	"github.com/samehelhawary/golara-framework/contrib/social"
	"github.com/samehelhawary/golara-framework/foundation"

	"helpdesk/app/providers"
)

// Providers lists the application's service providers: the source
// framework's bootstrap/providers.php. make:provider adds new ones here.
func Providers() []foundation.Provider {
	return []foundation.Provider{
		providers.AppServiceProvider{},
		social.Provider{},    // sign in with another service: contrib/social
		apitokens.Provider{}, // tokens for the API: contrib/apitokens (episode 59)
	}
}
