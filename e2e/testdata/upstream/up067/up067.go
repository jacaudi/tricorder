// Package up067 shows mutable globals.
package up067

import "time"

var count int // UP-67: mutable global var

var now = time.Now // UP-67: global func var

// Verbose controls logging output.
var Verbose bool // UP-67: exported behaviour-controlling package var

// Tick increments the counter.
func Tick() (int, time.Time) {
	count++
	if Verbose {
		count++
	}
	return count, now()
}
