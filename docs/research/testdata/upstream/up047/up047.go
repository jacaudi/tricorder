// Package up047 plants library panics (UP-47).
package up047

import "strconv"

// Parse parses s as an int.
func Parse(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err) // UP-47: panic for normal error handling in a library
	}
	return n
}

// Double returns twice n.
func Double(n int) int {
	return check(n) * 2
}

func check(n int) int {
	if n < 0 {
		panic("up047: negative input") // UP-47: internal panic escapes the package via Double (no recover)
	}
	return n
}

// MustParse parses s as an int and panics on failure.
func MustParse(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err) // UP-47 allowed: Must* (control)
	}
	return n
}
