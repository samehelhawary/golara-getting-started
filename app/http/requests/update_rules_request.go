package requests

import (
	"github.com/samehelhawary/golara-framework/http"
)

// UpdateRulesRequest is the deadline rules a manager sets (episode 64):
// working hours for each priority, and the shop's hours. A more urgent
// ticket never gets more time than a less urgent one.
//
// The rules are tags, so golara gen rules writes DecodeValidated too: it
// takes "12" from a form as well as 12 from JSON.
type UpdateRulesRequest struct {
	Urgent int `json:"urgent" validate:"required|integer|between:1,200"`
	High   int `json:"high" validate:"required|integer|between:1,200|gte:urgent"`
	Normal int `json:"normal" validate:"required|integer|between:1,200|gte:high"`
	Low    int `json:"low" validate:"required|integer|between:1,200|gte:normal"`
	Opens  int `json:"opens" validate:"required|integer|between:0,23"`
	Closes int `json:"closes" validate:"required|integer|between:1,24|gt:opens"`
}

// Authorize: the routes let only admins in.
func (r *UpdateRulesRequest) Authorize(c *http.Ctx) error { return nil }

// Messages say what to do, in our own words.
func (r *UpdateRulesRequest) Messages() map[string]string {
	return map[string]string{
		"*.between":  "Between :min and :max hours.",
		"high.gte":   "High can't get less time than urgent.",
		"normal.gte": "Normal can't get less time than high.",
		"low.gte":    "Low can't get less time than normal.",
		"closes.gt":  "The shop must close after it opens.",
		"*.required": "Fill this in.",
		"*.integer":  "Whole hours, such as 8.",
	}
}

// StoreHolidayRequest is a day the shop is closed: from today on, once.
type StoreHolidayRequest struct {
	Date string `json:"date" validate:"required|date_format:Y-m-d|after_or_equal:today|unique:holidays,date"` // 2026-12-26
	Name string `json:"name" validate:"required|string|max:60"`
}

// Authorize: the routes let only admins in.
func (r *StoreHolidayRequest) Authorize(c *http.Ctx) error { return nil }

// Messages say what to do, in our own words.
func (r *StoreHolidayRequest) Messages() map[string]string {
	return map[string]string{
		"date.required":       "Choose the day.",
		"date.after_or_equal": "Choose today or a day after.",
		"date.unique":         "That day is a holiday already.",
		"name.required":       "Name the holiday, such as Boxing Day.",
	}
}
