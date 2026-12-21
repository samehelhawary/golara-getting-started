package bootstrap

import (
	nethttp "net/http"

	"github.com/samehelhawary/golara-framework/contrib/apitokens"
	"github.com/samehelhawary/golara-framework/contrib/otel"
	"github.com/samehelhawary/golara-framework/contrib/social"
	"github.com/samehelhawary/golara-framework/foundation"

	"helpdesk/app/providers"
)

// Providers lists the application's service providers: the source
// framework's bootstrap/providers.php. make:provider adds new ones here.
func Providers() []foundation.Provider {
	return []foundation.Provider{
		apitokens.Provider{},
		// Traces of requests, queries, jobs and outgoing calls, sent to
		// OTEL_EXPORTER_OTLP_ENDPOINT: Jaeger in golara dock (episode 76).
		// Not the load balancer's checks, every few seconds.
		otel.Provider{Filter: func(r *nethttp.Request) bool { return r.URL.Path != "/health" }},
		providers.AppServiceProvider{},
		providers.DeskServiceProvider{},
		social.Provider{},
	}
}
