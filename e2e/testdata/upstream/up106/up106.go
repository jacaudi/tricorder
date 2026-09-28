// Package up106 quotes strings with '%s' and \"%s\" instead of %q.
package up106

import "fmt"

// Single quotes the name with single quotes.
func Single(name string) string {
	return fmt.Sprintf("name is '%s'", name) // UP-106: '%s' instead of %q
}

// Escaped quotes the name with escaped double quotes.
func Escaped(name string) string {
	return fmt.Sprintf("name is \"%s\"", name) // UP-106: "\"%s\"" instead of %q
}

// Wrap wraps err with the name in escaped double quotes.
func Wrap(name string, err error) error {
	return fmt.Errorf("open \"%s\": %w", name, err) // UP-106: "\"%s\"" in a non-Sprintf call
}
