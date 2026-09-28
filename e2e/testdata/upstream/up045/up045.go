// Package up045 plants fmt.Errorf with a static message (UP-45).
package up045

import "fmt"

// Fail returns a static error.
func Fail() error {
	return fmt.Errorf("up045: static message") // UP-45: fmt.Errorf without verbs
}
