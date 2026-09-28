// Package up031 shows doc-comment syntax mistakes, one per file, because
// gofmt reports only the first reformatted region of each file.
package up031

// Heading returns one.
//
// Old Style Heading
//
// The line above is an implicit old-style heading.
func Heading() int { return 1 } // UP-31: heading not written with "# "
