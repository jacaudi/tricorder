// Package up034 plants error-string style violations (UP-34).
package up034

import (
	"errors"
	"fmt"
)

// Capitalized returns an error whose message starts with a capital letter.
func Capitalized() error {
	return errors.New("Something went wrong") // UP-34: capitalized
}

// Period returns an error whose message ends with a period.
func Period() error {
	return errors.New("something went wrong.") // UP-34: trailing punctuation (.)
}

// Question returns an error whose message ends with a question mark.
func Question(n int) error {
	return fmt.Errorf("bad value %d?", n) // UP-34: trailing punctuation (?)
}
