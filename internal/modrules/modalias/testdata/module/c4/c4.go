// Package c4 imports the many library under a name printed through a line directive.
package c4

import (
//line ../a/adjusted.go:50:1
	m4 "fixture/modalias/lib/many"
)

// Name returns the many library's name.
func Name() string { return m4.Name }
