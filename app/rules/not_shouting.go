package rules

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/samehelhawary/golara-framework/validation"
)

// NotShouting refuses a text written all in capitals, LIKE THIS.
type NotShouting struct{}

// RuleName names the rule in messages: "subject.not_shouting".
func (NotShouting) RuleName() string { return "not_shouting" }

// Validate passes a text with at least one small letter, or with fewer
// than six letters (such as "SOS").
func (NotShouting) Validate(v *validation.Value) error {
	text, _ := v.Value.(string)
	letters := 0
	for _, r := range text {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	if letters < 6 || strings.ToUpper(text) != text {
		return nil
	}
	return fmt.Errorf("Please write the %s without capitals only. We read every ticket.", v.Attribute)
}
