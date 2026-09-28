// Package up038 plants an exported func returning a concrete error type (UP-38).
package up038

import "fmt"

// ParseError reports the line a parse failed on.
type ParseError struct {
	Line int
}

// Error implements error.
func (e *ParseError) Error() string {
	return fmt.Sprintf("up038: parse failed at line %d", e.Line)
}

// Parse validates s and reports failures as *ParseError.
func Parse(s string) *ParseError { // UP-38: concrete error type, not error
	if s == "" {
		return &ParseError{Line: 1}
	}
	return nil
}
