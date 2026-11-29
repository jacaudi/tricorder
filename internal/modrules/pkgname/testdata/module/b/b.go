// Package b shadows ign and tally.
package b

import (
	"example.com/pn/ign"
	"example.com/pn/tally"
)

// F declares a local named ign.
func F() {
	var ign = 1
	_ = ign
}

var _ = ign.Unused

// G declares a local named tally.
func G() int {
	tally := tally.N
	return tally
}
