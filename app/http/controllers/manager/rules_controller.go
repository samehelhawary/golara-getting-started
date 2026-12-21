package manager

import (
	"time"

	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/bridge"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/support/chrono"
	"github.com/samehelhawary/golara-framework/validation"

	"helpdesk/app/deadline"
	"helpdesk/app/desk"
	"helpdesk/app/http/requests"
	"helpdesk/app/models"
)

// RulesController lets managers set the deadline rules and the holidays
// (episode 64).
type RulesController struct{}

// Edit is the rules page: resources/js/Pages/Manager/Rules.jsx.
func (RulesController) Edit(c *http.Ctx) error {
	rules, err := desk.Rules(c)
	if err != nil {
		return err
	}
	return bridge.Render(c, "Manager/Rules", bridge.Props{
		"rules": rules,
		// Functions run only when the prop is sent: a partial reload of
		// "numbers" doesn't read the holidays, and the other way round.
		"holidays": func(c *http.Ctx) (any, error) {
			today := chrono.Now(c).Format(time.DateOnly)
			return strata.Query[*models.Holiday](c).Where(models.HolidayColDate, ">=", today).OrderBy(models.HolidayColDate).Get(c)
		},
		"numbers": func(c *http.Ctx) (any, error) { return liveNumbers(c) },
	})
}

// liveNumbers are the desk's numbers right now, with when the next
// tickets would be due by the rules as they are saved.
func liveNumbers(c *http.Ctx) (map[string]any, error) {
	now := chrono.Now(c)
	n, err := desk.CountNumbers(c, now)
	if err != nil {
		return nil, err
	}
	rules, err := desk.Policy(c)
	if err != nil {
		return nil, err
	}
	due := map[string]time.Time{}
	for _, p := range []string{"urgent", "high", "normal", "low"} {
		t := deadline.Ticket{Priority: p, Created: now}
		if err := rules.SetDue(&t); err != nil {
			return nil, err
		}
		due[p] = t.Due
	}
	return map[string]any{"open": n.Open, "late": n.Late, "due": due, "at": now}, nil
}

// Update saves the rules. Tickets that have a deadline keep it; new ones
// and those whose priority changes get the new rules.
func (RulesController) Update(c *http.Ctx) error {
	req, err := validation.Validated[requests.UpdateRulesRequest](c)
	if err != nil {
		return err
	}
	rules, err := desk.Rules(c)
	if err != nil {
		return err
	}
	rules.Urgent, rules.High, rules.Normal, rules.Low = req.Urgent, req.High, req.Normal, req.Low
	rules.Opens, rules.Closes = req.Opens, req.Closes
	if u, ok := auth.UserAs[*models.User](c); ok {
		rules.UpdatedBy = &u.ID
	}
	if err := strata.Save(c, rules); err != nil {
		return err
	}
	if err := desk.ForgetPolicy(c); err != nil {
		return err
	}
	return routing.Redirect(c).Route("manager.rules").With("status", "Saved. New tickets get the new rules.").Send()
}

// StoreHoliday adds a day the shop is closed.
func (RulesController) StoreHoliday(c *http.Ctx) error {
	req, err := validation.Validated[requests.StoreHolidayRequest](c)
	if err != nil {
		return err
	}
	date, err := time.Parse(time.DateOnly, req.Date)
	if err != nil {
		return err
	}
	if err := strata.Save(c, &models.Holiday{Date: date, Name: req.Name}); err != nil {
		return err
	}
	if err := desk.ForgetPolicy(c); err != nil {
		return err
	}
	return routing.Redirect(c).Route("manager.rules").With("status", req.Name+" is a holiday now.").Send()
}

// DestroyHoliday makes a holiday a working day again.
func (RulesController) DestroyHoliday(c *http.Ctx) error {
	h, err := strata.Query[*models.Holiday](c).FindOrFail(c, c.Param("holiday"))
	if err != nil {
		return err
	}
	if err := strata.Delete(c, h); err != nil {
		return err
	}
	if err := desk.ForgetPolicy(c); err != nil {
		return err
	}
	return routing.Redirect(c).Route("manager.rules").With("status", h.Name+" is a working day again.").Send()
}
