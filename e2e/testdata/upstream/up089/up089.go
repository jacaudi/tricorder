// Package up089 shows positional struct literals.
package up089

import "time"

// Pair holds two ints.
type Pair struct {
	A, B int
}

// Err builds an imported struct positionally.
func Err() *time.ParseError { //nolint:tricorder // typednilerr: incidental, not UP-38 evidence
	return &time.ParseError{"layout", "value", "elem", "rest", "msg"} // UP-89: unkeyed imported type
}

// Local builds a local struct positionally.
func Local() Pair {
	return Pair{1, 2} // UP-89: unkeyed local type
}
