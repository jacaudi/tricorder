// Package up057 shows embedded and pointer mutexes.
package up057

import "sync"

// Counter counts events.
type Counter struct {
	sync.Mutex // UP-57: embedded mutex in an exported type
	n          int
}

type cache struct {
	sync.RWMutex // UP-57: embedded mutex in an unexported type
	m            map[string]int
}

// Registry holds names.
type Registry struct {
	mu    *sync.Mutex // UP-57: pointer mutex field
	names []string
}

// Inc increments the counter.
func (c *Counter) Inc() {
	c.Lock()
	defer c.Unlock()
	c.n++
}

// Add records a name.
func (r *Registry) Add(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.names = append(r.names, name)
}

// Lookup reads a cached value.
func Lookup(key string) int {
	c := &cache{m: map[string]int{}}
	c.RLock()
	defer c.RUnlock()
	return c.m[key]
}
