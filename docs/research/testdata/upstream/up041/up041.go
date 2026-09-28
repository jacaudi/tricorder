// Package up041 plants filler words in error wrap context (UP-41).
package up041

import "fmt"

// Load runs fn and wraps its error.
func Load(fn func() error) error {
	if err := fn(); err != nil {
		return fmt.Errorf("failed to load config: %w", err) // UP-41: "failed to"
	}
	return nil
}

// Save runs fn and wraps its error.
func Save(fn func() error) error {
	if err := fn(); err != nil {
		return fmt.Errorf("error saving config: %w", err) // UP-41: "error" filler
	}
	return nil
}
