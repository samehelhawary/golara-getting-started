package desk

import (
	"context"

	"helpdesk/app/tenant"
)

// ShopName is the name of the context's shop (episode 69), for the pages
// and the mails. It comes with the context: rendering needs no query.
func ShopName(ctx context.Context) string { return tenant.Name(ctx) }
