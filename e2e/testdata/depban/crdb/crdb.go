// Package crdb wraps errors with stack traces.
package crdb

import "github.com/cockroachdb/errors"

// Wrap adds context to err.
func Wrap(err error) error {
	return errors.Wrap(err, "load")
}
