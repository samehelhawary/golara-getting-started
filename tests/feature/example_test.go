// Package feature holds the application's feature tests: HTTP requests
// against the booted application (the source framework's tests/Feature).
package feature

import (
	"testing"
)

// A basic feature test example.
func TestTheApplicationReturnsASuccessfulResponse(t *testing.T) {
	app := newApp(t)

	app.Get("/").AssertOk().AssertSee("Need a hand with your bike?")
}
