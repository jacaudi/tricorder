// Package up078 shows ints used for time.
package up078

import "time"

// Config configures polling.
type Config struct {
	Interval int // UP-78: int time field without a unit in its name
}

// Poll returns the wait for timeout seconds.
func Poll(timeout int) time.Duration { // UP-78: int for a duration instead of time.Duration
	return time.Duration(timeout) * time.Second
}

// Started returns the start time.
func Started() int64 {
	stamp := time.Now().Unix() // UP-78: epoch int without a unit in its name
	return stamp
}

// Every returns the polling interval.
func (c Config) Every() time.Duration {
	return time.Duration(c.Interval) * time.Second
}
