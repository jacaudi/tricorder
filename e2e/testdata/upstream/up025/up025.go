// Package up025 shows a dot import in library code.
package up025

import . "strings" // UP-25: dot import

// Upper upper-cases s.
func Upper(s string) string { return ToUpper(s) }
