// Package up018 shows badly named error variables and types.
package up018

import "errors"

// NotFound is returned when nothing matches.
var NotFound = errors.New("not found") // UP-18: exported error var without Err prefix

var missing = errors.New("missing") // UP-18: unexported error var without err prefix

// BadInput reports invalid input.
type BadInput struct{ Field string } // UP-18: error type not ending in Error

// Error implements error.
func (b *BadInput) Error() string { return "bad input: " + b.Field }

// Lookup returns an error for empty keys.
func Lookup(key string) error {
	switch key {
	case "":
		return NotFound
	case "?":
		return missing
	default:
		return &BadInput{Field: key}
	}
}
