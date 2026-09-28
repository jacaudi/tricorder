// Package up110 converts a constant string to bytes inside a loop.
package up110

import "io"

// Repeat writes the header n times.
func Repeat(w io.Writer, n int) error {
	for range n {
		if _, err := w.Write([]byte("header")); err != nil { // UP-110: []byte("const") in a loop
			return err
		}
	}
	return nil
}
