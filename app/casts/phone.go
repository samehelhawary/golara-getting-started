package casts

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// Phone is a phone number, stored as digits with a leading plus, such as
// "+31612345678", however it was typed: "+31 (0)6 1234 5678" or
// "0031 6-12345678". A custom cast: Strata reads it with Scan and writes it
// with Value.
type Phone struct {
	Number string
}

// ParsePhone cleans up a typed number.
func ParsePhone(typed string) Phone {
	typed = strings.ReplaceAll(typed, "(0)", "")
	var b strings.Builder
	for i, r := range strings.TrimSpace(typed) {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '+' && i == 0:
			b.WriteRune(r)
		}
	}
	n := b.String()
	if strings.HasPrefix(n, "00") {
		n = "+" + n[2:]
	}
	return Phone{Number: n}
}

// Scan reads the column (and the values strata.Fill assigns).
func (p *Phone) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*p = Phone{}
	case string:
		*p = ParsePhone(v)
	case []byte:
		*p = ParsePhone(string(v))
	default:
		return fmt.Errorf("phone: cannot scan %T", src)
	}
	return nil
}

// Value is what is written: the clean digits.
func (p Phone) Value() (driver.Value, error) { return p.Number, nil }

// String groups the digits for reading: "+31 612 345 678".
func (p Phone) String() string {
	n := p.Number
	if len(n) < 7 {
		return n
	}
	head, rest := n[:3], n[3:]
	var groups []string
	for len(rest) > 3 {
		groups = append(groups, rest[:3])
		rest = rest[3:]
	}
	return strings.Join(append([]string{head}, append(groups, rest)...), " ")
}

// MarshalJSON writes the clean digits.
func (p Phone) MarshalJSON() ([]byte, error) { return json.Marshal(p.Number) }
