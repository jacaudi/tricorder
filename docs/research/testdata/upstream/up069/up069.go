// Package up069 shows a redundant type on a top-level var.
package up069

import "errors"

// ErrMissing reports a missing value.
var ErrMissing error = errors.New("missing") // UP-69: redundant type on top-level var

// Check returns ErrMissing for an empty value.
func Check(v string) error {
	if v == "" {
		return ErrMissing
	}
	return nil
}
