// Package up042 plants %w placed before the context (UP-42).
package up042

import (
	"errors"
	"fmt"
)

// ErrInvalid marks invalid input.
var ErrInvalid = errors.New("up042: invalid input")

// Step runs fn and wraps its error.
func Step(fn func() error) error {
	if err := fn(); err != nil {
		return fmt.Errorf("%w: run step", err) // UP-42: %w not at the end
	}
	return nil
}

// Validate rejects empty names.
func Validate(name string) error {
	if name == "" {
		return fmt.Errorf("%w: empty name %q", ErrInvalid, name) // UP-42 allowed: sentinel as category (control)
	}
	return nil
}
