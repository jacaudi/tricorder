// Package up105 shows an overly long line.
package up105

// Message returns a long message.
func Message() string {
	return "this line is deliberately far longer than ninety-nine columns to show the line length rule" // UP-105: over 99 columns
}
