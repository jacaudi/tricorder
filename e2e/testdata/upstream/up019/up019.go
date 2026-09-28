// Package up019 shows Must-style naming and call-site violations.
package up019

import "strconv"

// ParseOrDie parses s and panics on error.
func ParseOrDie(s string) int { // UP-19: panics on error but not named Must*
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

// MustParse parses s and panics on error.
func MustParse(s string) int {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		panic(err)
	}
	return int(n)
}

// Handle parses a request value.
func Handle(s string) int { return MustParse(s) } // UP-19: Must* called outside package init or tests
