package desk

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/samehelhawary/golara-framework/container"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http/client"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/models"
)

// Directory is the company directory (episode 61): for an email address,
// the company the person works for and their time zone. Every call to it
// goes through this type, so tests fake one place.
type Directory struct {
	BaseURL string
	Key     string
	Timeout time.Duration // per attempt; 2 seconds when zero
}

// Person is what the directory knows about an address.
type Person struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Company  string `json:"company"`
	TimeZone string `json:"time_zone"`
}

// NewDirectory is the directory of services.directory in the
// configuration: the container builds it once (episode 66).
//
//golara:singleton
//golara:inject url=config:services.directory.url key=config:services.directory.key timeout=config:services.directory.timeout
func NewDirectory(url, key, timeout string) *Directory {
	d, _ := time.ParseDuration(timeout)
	return &Directory{BaseURL: url, Key: key, Timeout: d}
}

// TheDirectory is the container's Directory.
func TheDirectory(ctx context.Context) *Directory {
	return must(container.Make[*Directory](foundation.FromContext(ctx).Container()))
}

func (d Directory) request() *client.PendingRequest { return d.configure(client.New()) }

// configure gives a request the directory's address, key, timeout and
// retries: a single request, or one of a pool's.
func (d Directory) configure(r *client.PendingRequest) *client.PendingRequest {
	return r.
		BaseURL(d.BaseURL).
		WithToken(d.Key).
		AcceptJSON().
		Timeout(cmp.Or(d.Timeout, 2*time.Second)).
		// Three tries, 300 ms apart, for what may pass: no answer, a timeout,
		// a 5xx. A 4xx won't change if we ask again. RetryThrow(false): a
		// failed answer comes back as an answer, so a 404 ("nobody with that
		// address") is read as one, not as an error.
		Retry(3, 300*time.Millisecond, client.RetryWhen(func(err error, _ *client.PendingRequest) bool {
			var failed *client.RequestError
			return !errors.As(err, &failed) || failed.Status() >= 500
		}), client.RetryThrow(false))
}

// LookUp asks about one address. found is false when the directory
// doesn't know it; err is for a directory that didn't answer.
func (d Directory) LookUp(ctx context.Context, email string) (p Person, found bool, err error) {
	resp, err := d.request().Get(ctx, "/v1/people/"+url.PathEscape(email))
	if err != nil {
		return p, false, fmt.Errorf("directory: %w", err)
	}
	defer resp.Close()
	if resp.NotFound() {
		return p, false, nil
	}
	if err := resp.Throw(); err != nil {
		return p, false, fmt.Errorf("directory: %w", err)
	}
	if err := resp.Decode(&p); err != nil {
		return p, false, fmt.Errorf("directory: %w", err)
	}
	return p, true, nil
}

// Set says whether a directory is configured (DIRECTORY_URL). Without one,
// as in the tests that don't fake it, nobody is looked up.
func (d Directory) Set() bool { return d.BaseURL != "" }

// FillIn asks the directory about the customer and saves what it says. An
// address it doesn't know is looked up too: it isn't asked again.
func FillIn(ctx context.Context, customer *models.Customer) error {
	d := TheDirectory(ctx)
	if !d.Set() {
		return nil
	}
	p, found, err := d.LookUp(ctx, customer.Email)
	if err != nil {
		return err
	}
	return save(ctx, customer, p, found)
}

// FillInMany looks up many customers at once, a few requests at a time,
// and saves each answer. It returns how many it filled in, and the first
// error of those the directory didn't answer; the others are saved.
func FillInMany(ctx context.Context, customers []*models.Customer, atOnce int) (int, error) {
	d := TheDirectory(ctx)
	if !d.Set() {
		return 0, nil
	}
	res := client.RunPool(ctx, func(pool *client.Pool) {
		for i, c := range customers {
			_, _ = d.configure(pool.As(fmt.Sprint(i))).Get(ctx, "/v1/people/"+url.PathEscape(c.Email))
		}
	}, client.Concurrency(atOnce))

	var firstErr error
	n := 0
	for i, c := range customers {
		resp, err := res.Get(fmt.Sprint(i))
		if err == nil && !resp.NotFound() {
			err = resp.Throw()
		}
		if err != nil {
			firstErr = cmp.Or(firstErr, fmt.Errorf("directory: %s: %w", c.Email, err))
			continue
		}
		var p Person
		found := !resp.NotFound()
		if found {
			if err := resp.Decode(&p); err != nil {
				firstErr = cmp.Or(firstErr, fmt.Errorf("directory: %s: %w", c.Email, err))
				continue
			}
		}
		if err := save(ctx, c, p, found); err != nil {
			return n, err
		}
		n++
	}
	return n, firstErr
}

func save(ctx context.Context, customer *models.Customer, p Person, found bool) error {
	now := chrono.Now(ctx)
	customer.LookedUpAt = &now
	if found {
		if _, err := time.LoadLocation(p.TimeZone); err != nil {
			p.TimeZone = "" // a zone we can't use is no zone
		}
		customer.Company, customer.TimeZone = nonEmpty(p.Company), nonEmpty(p.TimeZone)
		// A name that is only our guess from the address ("lena.berg")
		// gives way to the directory's.
		if p.Name != "" && customer.Name == nameFrom(customer.Email) {
			customer.Name = p.Name
		}
	}
	return strata.Save(ctx, customer)
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
