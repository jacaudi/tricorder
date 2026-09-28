// Package up111 builds strings piecemeal without strings.Builder or Fprintf.
package up111

import (
	"fmt"
	"io"
)

// Join concatenates parts.
func Join(parts []string) string {
	s := ""
	for _, p := range parts {
		s += p // UP-111: += in a loop instead of strings.Builder
	}
	return s
}

// Emit writes n as a line.
func Emit(w io.Writer, n int) error {
	_, err := w.Write([]byte(fmt.Sprintf("n=%d\n", n))) // UP-111: Write([]byte(Sprintf)) instead of Fprintf
	return err
}
