// Package up064 shows function-style atomics on plain integers.
package up064

import "sync/atomic"

// Stats counts hits.
type Stats struct {
	hits int64
}

// Hit records a hit.
func (s *Stats) Hit() int64 {
	return atomic.AddInt64(&s.hits, 1) // UP-64: raw atomic call on a plain int field
}

// Counter counts with an exported field.
type Counter struct {
	N int32
}

// Inc increments N.
func (c *Counter) Inc() int32 {
	return atomic.AddInt32(&c.N, 1) // UP-64: raw atomic call on an exported plain int field
}
