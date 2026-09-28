// Package up093 shows adjacent related declarations left ungrouped.
package up093

import "errors"
import "strings" // UP-93: ungrouped import

// MinLen is the minimum length.
const MinLen = 1

// MaxLen is the maximum length.
const MaxLen = 10 // UP-93: ungrouped const

// ErrShort reports a short input.
var ErrShort = errors.New("short")

// ErrLong reports a long input.
var ErrLong = errors.New("long") // UP-93: ungrouped var

// Name is a name.
type Name string

// Label is a label.
type Label string // UP-93: ungrouped type

// Check validates n.
func Check(n Name) (Label, error) {
	switch {
	case len(n) < MinLen:
		return "", ErrShort
	case len(n) > MaxLen:
		return "", ErrLong
	}
	return Label(strings.ToUpper(string(n))), nil
}
