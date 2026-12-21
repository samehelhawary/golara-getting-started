package middleware

import (
	"strings"

	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/database/strata"
	gerrors "github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/http"

	"helpdesk/app/models"
	"helpdesk/app/tenant"
)

// SetShop gives the request its shop (episode 69): the first part of the
// address names it (harbour.localhost is Harbour Cycles), and any other
// address is Northlight's. Staff work only in their own shop.
func SetShop(next http.Handler) http.Handler {
	return func(c *http.Ctx) error {
		id, name := tenant.Northlight, tenant.Name(c)
		// An address with no subdomain, as localhost, is Northlight's
		// without asking the database.
		if host, _, sub := strings.Cut(c.Host(), "."); sub {
			shop, found, err := strata.Query[*models.Shop](c).Where(models.ShopColHost, host).First(c)
			if err != nil {
				return err
			}
			if found {
				id, name = shop.ID, shop.Name
			}
		}
		c.R = c.R.WithContext(tenant.WithShop(c.R.Context(), id, name))
		if user, ok := auth.UserAs[*models.User](c); ok && user.IsStaff() && user.ShopID != id {
			return gerrors.Abort(403, "This account works for another shop.")
		}
		return next(c)
	}
}
