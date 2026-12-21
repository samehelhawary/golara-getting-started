// Package views holds the application's Katana templates
// (*.katana.html) and the Go code "golara gen views" compiles them into
// (zz_*.katana.go, one file per template). Importing the package
// registers every view by name (welcome, auth.login, …); handlers render
// them with their generated functions:
//
//	return http.RenderView(c, 200, views.Welcome, views.WelcomeData{})
//
// Templates call the source framework's view helpers by name: route,
// url, asset, old, config, session, csrf_token, __ and the others listed
// in the Katana documentation. The functions below add helpers of the
// application's own.
package views

import (
	"fmt"
	"time"

	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/http/middleware"
	"github.com/samehelhawary/golara-framework/katana"
	"github.com/samehelhawary/golara-framework/routing"

	appmiddleware "helpdesk/app/http/middleware"
)

// ctxOf returns the request a view renders for; nil outside a request.
func ctxOf(w *katana.Writer) *http.Ctx {
	c, _ := katana.RequestOf(w).(*http.Ctx)
	return c
}

// routeIs reports whether the current route has one of the names (the
// source framework's request()->routeIs()).
func routeIs(w *katana.Writer, names ...string) bool {
	c := ctxOf(w)
	if c == nil {
		return false
	}
	rt := routing.CurrentRoute(c)
	return rt != nil && rt.Named(names...)
}

// hasRoute reports whether a route has the name (Route::has).
func hasRoute(w *katana.Writer, name string) bool {
	c := ctxOf(w)
	if c == nil {
		return false
	}
	_, err := routing.URLFor(c).Route(name)
	return err == nil
}

// requestID is the number of the request, to quote when something went
// wrong. Empty outside a request.
func requestID(w *katana.Writer) string {
	if c := ctxOf(w); c != nil {
		return middleware.RequestIDFrom(c)
	}
	return ""
}

// madeIn is how long the page took to make so far, for the bottom of the
// page: "3.1 ms" (episode 51); "" outside a request.
func madeIn(w *katana.Writer) string {
	c := ctxOf(w)
	if c == nil {
		return ""
	}
	d, ok := appmiddleware.Took(c)
	if !ok {
		return ""
	}
	if d < 10*time.Millisecond {
		return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000)
	}
	return fmt.Sprintf("%d ms", d.Milliseconds())
}

// version is the framework version.
func version() string { return foundation.FrameworkVersion() }
