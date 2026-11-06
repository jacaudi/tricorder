// Package up106 quotes strings with '%s' and \"%s\" instead of %q.
package up106

import "fmt"

// Single quotes the name with single quotes.
func Single(name string) string {
	return fmt.Sprintf("name is '%s'", name) // UP-106 not reported (D191): Sprintf output may feed SQL or shell (control)
}

// Escaped quotes the name with escaped double quotes.
func Escaped(name string) string {
	return fmt.Sprintf("name is \"%s\"", name) // UP-106: "\"%s\"" instead of %q
}

// Wrap wraps err with the name in escaped double quotes.
func Wrap(name string, err error) error {
	return fmt.Errorf("open \"%s\": %w", name, err) // UP-106: "\"%s\"" in a non-Sprintf call
}

// Print prints the name in single quotes.
func Print(name string) {
	fmt.Printf("name is '%s'\n", name) // UP-106: '%s' in a human-output call
}
