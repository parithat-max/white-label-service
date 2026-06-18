// Package valueobject holds immutable domain primitives identified only by
// their value (no identity, no lifecycle). They live next to the aggregates
// that own them.
package valueobject

import "errors"

// ErrInvalidEmail is returned by NewEmail when the input fails the
// non-empty + contains-@-sign sanity check.
var ErrInvalidEmail = errors.New("invalid email")

// Email is the canonical email value. Constructed only via NewEmail so the
// invariant is enforced at the boundary.
type Email struct {
	v string
}

// NewEmail validates and returns an Email value.
func NewEmail(raw string) (Email, error) {
	if raw == "" || !contains(raw, '@') {
		return Email{}, ErrInvalidEmail
	}
	return Email{v: raw}, nil
}

// String returns the underlying email string.
func (e Email) String() string { return e.v }

// Equal compares two Email values by their underlying string.
func (e Email) Equal(other Email) bool { return e.v == other.v }

func contains(s string, r byte) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == r {
			return true
		}
	}
	return false
}