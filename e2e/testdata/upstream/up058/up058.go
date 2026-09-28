// Package up058 shows copied locks and copied pointer-method values.
package up058

import (
	"bytes"
	"sync"
)

// Guarded holds a value behind a lock.
type Guarded struct {
	mu sync.Mutex
	v  int
}

// Set stores v.
func (g *Guarded) Set(v int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.v = v
}

// Snapshot copies the guarded value.
func Snapshot(g *Guarded) int {
	c := *g // UP-58: copies a lock
	return c.v
}

// Dup copies a buffer.
func Dup(b *bytes.Buffer) int {
	c := *b // UP-58: copies a value whose methods are on *T
	return c.Len()
}
