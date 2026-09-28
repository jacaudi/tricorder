// Package up109 converts primitives with fmt instead of strconv.
package up109

import "fmt"

// Int formats n with fmt.Sprint.
func Int(n int) string {
	return fmt.Sprint(n) // UP-109: fmt.Sprint for an int
}

// Int64 formats n with a %d verb.
func Int64(n int64) string {
	return fmt.Sprintf("%d", n) // UP-109: Sprintf("%d") for an int64
}

// Bool formats b with a %t verb.
func Bool(b bool) string {
	return fmt.Sprintf("%t", b) // UP-109: Sprintf("%t") for a bool
}
