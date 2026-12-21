package views

import (
	"strings"
	"time"

	"github.com/samehelhawary/golara-framework/katana"
	"github.com/samehelhawary/golara-framework/support/chrono"

	"helpdesk/app/models"
)

// companyOf is the customer's company from the directory (episode 61); ""
// when it isn't known.
func companyOf(c *models.Customer) string {
	if c == nil || c.Company == nil {
		return ""
	}
	return *c.Company
}

// theirTime is the customer's own time now, "14:05 in London", so the
// team knows whether it's night where they are; "" without a time zone.
func theirTime(w *katana.Writer, c *models.Customer) string {
	if c == nil || c.TimeZone == nil {
		return ""
	}
	zone, err := time.LoadLocation(*c.TimeZone)
	if err != nil {
		return ""
	}
	city := *c.TimeZone
	if i := strings.LastIndex(city, "/"); i >= 0 {
		city = city[i+1:]
	}
	return chrono.Now(w.Context()).In(zone).Format("15:04") + " in " + strings.ReplaceAll(city, "_", " ")
}
