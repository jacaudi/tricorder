// Package up071 shows pointer-to-interface and pointer-to-save-bytes parameters.
package up071

import "io"

// ReadAll reads everything from the reader r points to.
func ReadAll(r *io.Reader) ([]byte, error) { // UP-71: pointer to interface
	return io.ReadAll(*r)
}

// Greet returns a greeting for the name that name points to.
func Greet(name *string) string { // UP-71: pointer param only dereferenced (saving bytes)
	return "hello " + *name
}
