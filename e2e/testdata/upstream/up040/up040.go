// Package up040 plants in-band error sentinels (UP-40).
package up040

import (
	"strconv"
	"strings"
)

// Port parses s as a port number, or returns -1 when s is not a number.
func Port(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1 // UP-40: in-band -1
	}
	return n
}

// Scheme returns the scheme of u, or "" when u has none.
func Scheme(u string) string {
	before, _, ok := strings.Cut(u, "://")
	if !ok {
		return "" // UP-40: in-band ""
	}
	return before
}
