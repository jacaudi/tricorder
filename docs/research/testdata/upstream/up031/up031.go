// Package up031 shows doc-comment syntax mistakes.
package up031

// Heading returns one.
//
// Old Style Heading
//
// The line above is an implicit old-style heading.
func Heading() int { return 1 } // UP-31: heading not written with "# "

// Note returns one.
//
// BUG: the note above has no uid.
func Note() int { return 1 } // UP-31: note not in MARKER(uid): form

// Wrapped returns one when the wrapped line
//   is indented by accident, which makes it a code block.
func Wrapped() int { return 1 } // UP-31: accidental code block

// Nested returns one.
//
//   - outer item
//     - inner item
func Nested() int { return 1 } // UP-31: nested list
