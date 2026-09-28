// Package up078 shows ints used for time.
package up078

import "time"

// Config configures polling.
type Config struct {
	Interval int // UP-78: int time field without a unit in its name
}

// Poll returns the deadline for a wait of timeout.
func Poll(timeout int) int { // UP-78: int for a duration instead of time.Duration
	return timeout * 2
}

// Started returns the start time.
func Started() int64 {
	stamp := time.Now().Unix() // UP-78: epoch int without a unit in its name
	return stamp
}
