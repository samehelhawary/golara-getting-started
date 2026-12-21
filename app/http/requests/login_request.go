// Package requests holds the application's form requests: types whose
// Rules validate a request before a controller uses it
// (validation.Validated[T]).
package requests

import (
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/cache/ratelimit"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/support/str"
	"github.com/samehelhawary/golara-framework/translation"
	"github.com/samehelhawary/golara-framework/validation"
)

// LoginRequest is a sign-in attempt.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Rules are the validation rules of the request.
func (*LoginRequest) Rules() validation.Rules {
	return validation.Rules{
		"email":    "required|string|email",
		"password": "required|string",
	}
}

// maxAttempts is how many failed sign-ins an address and IP may make per
// minute; maxAttemptsPerIP is how many one IP may make for any addresses.
const (
	maxAttempts      = 5
	maxAttemptsPerIP = 20
)

// Authenticate attempts to sign in with the request's credentials,
// remembering the user when the "remember" box is checked. Failures are
// rate limited per address and IP.
func (r *LoginRequest) Authenticate(c *http.Ctx) error {
	limiter := foundation.FromContext(c).RateLimiter()
	// Two counts: this address from this IP, and this IP for any address,
	// so one machine can't try five passwords on each of a thousand users.
	key, ipKey := r.throttleKey(c), "login|"+c.IP()
	if err := ensureNotLimited(c, limiter, key, maxAttempts); err != nil {
		return err
	}
	if err := ensureNotLimited(c, limiter, ipKey, maxAttemptsPerIP); err != nil {
		return err
	}
	ok, err := auth.Attempt(c, auth.Credentials{"email": r.Email, "password": r.Password}, c.Boolean("remember"))
	if err != nil {
		return err
	}
	if !ok {
		for _, k := range []string{key, ipKey} {
			if _, err := limiter.Hit(c, k, time.Minute); err != nil {
				return err
			}
		}
		return validation.NewError(map[string][]string{"email": {translation.T(c, "auth.failed")}})
	}
	// Only the address starts again: clearing the IP's count would let one
	// good account reset it between guesses.
	return limiter.Clear(c, key)
}

// ensureNotLimited fails with the "auth.throttle" message, and fires
// auth.Lockout, once key has used its attempts.
func ensureNotLimited(c *http.Ctx, limiter *ratelimit.Limiter, key string, max int) error {
	limited, err := limiter.TooManyAttempts(c, key, max)
	if err != nil || !limited {
		return err
	}
	if err := auth.Fire(c, foundation.FromContext(c).Events(), auth.Lockout{Request: c}); err != nil {
		return err
	}
	wait, err := limiter.AvailableIn(c, key)
	if err != nil {
		return err
	}
	seconds := int(math.Ceil(wait.Seconds()))
	return validation.NewError(map[string][]string{"email": {translation.T(c, "auth.throttle", translation.Args{
		"seconds": strconv.Itoa(seconds),
		"minutes": strconv.Itoa(int(math.Ceil(float64(seconds) / 60))),
	})}})
}

// throttleKey is the rate limiting key: the address and the client IP.
func (r *LoginRequest) throttleKey(c *http.Ctx) string {
	return str.Transliterate(str.Lower(r.Email), "?", false) + "|" + c.IP()
}

// CurrentPassword is the current_password rule: the value must be the
// signed-in user's password (hash is their stored password hash).
func CurrentPassword(c *http.Ctx, hash string) validation.RuleFn {
	return func(v *validation.Value) error {
		plain, _ := v.Value.(string)
		if !foundation.FromContext(c).Hash().Check(plain, hash) {
			// The message of the validation.current_password line.
			return errors.New(translation.T(c, "validation.current_password"))
		}
		return nil
	}
}
