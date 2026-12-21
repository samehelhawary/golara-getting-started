package rules

import (
	"errors"
	"unicode"

	"github.com/samehelhawary/golara-framework/translation"
	"github.com/samehelhawary/golara-framework/validation"
)

// NotShouting refuses a text written all in capitals, LIKE THIS.
type NotShouting struct{}

// RuleName names the rule in messages: "subject.not_shouting".
func (NotShouting) RuleName() string { return "not_shouting" }

// Validate refuses a text of at least six capitals and no small letters,
// when capitals are most of its letters. "SOS" passes, and so does a text
// in Arabic, which has no small letters: it has no capitals either
// (episode 67).
func (NotShouting) Validate(v *validation.Value) error {
	text, _ := v.Value.(string)
	upper, lower, other := 0, 0, 0
	for _, r := range text {
		switch {
		case unicode.IsUpper(r):
			upper++
		case unicode.IsLower(r):
			lower++
		case unicode.IsLetter(r):
			other++
		}
	}
	if upper < 60 || lower > 0 || other >= upper {
		return nil
	}
	// The message is in the language files (episode 67); validation puts
	// the field's name in place of :attribute.
	return errors.New(translation.T(v.Context(), "validation.not_shouting"))
}
