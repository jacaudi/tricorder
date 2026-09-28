// Package up108 calls *f formatting functions with nothing to format.
package up108

import (
	"fmt"
	"io"
)

// Hello writes a fixed greeting.
func Hello(w io.Writer) error {
	_, err := fmt.Fprintf(w, "hello\n") // UP-108: Fprintf with nothing to format
	return err
}

// Label returns a fixed label.
func Label() string {
	return fmt.Sprintf("label") // UP-108: Sprintf with nothing to format
}

// Fail returns a fixed error.
func Fail() error {
	return fmt.Errorf("aborted") // UP-108: Errorf with nothing to format (C08)
}
