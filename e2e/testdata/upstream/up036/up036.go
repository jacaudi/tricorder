// Package up036 plants discarded errors (UP-36).
package up036

import "io"

// Discard writes to w and ignores both write errors.
func Discard(w io.Writer) {
	_, _ = w.Write([]byte("a")) // UP-36: error assigned to _
	w.Write([]byte("b"))        // UP-36: error-returning call as a statement
}
