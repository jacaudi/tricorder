// Package b references a.Walker twice.
package b

import "fixture/refs/a"

// Use takes a Walker and returns it.
func Use(w a.Walker) a.Walker { return w }
