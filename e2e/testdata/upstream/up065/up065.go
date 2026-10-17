// Package up065 shows cleanup without defer.
package up065

import (
	"os"
	"sync"
)

// Store is a locked map.
type Store struct {
	mu sync.Mutex
	m  map[string]int
}

// Get reads a key.
func (s *Store) Get(k string) int {
	s.mu.Lock() // UP-65 declined (D180): short straight-line section (control)
	v := s.m[k]
	s.mu.Unlock()
	return v
}

// HostsSize returns the size of the hosts file.
func HostsSize() (int64, error) {
	f, err := os.Open("/etc/hosts") // UP-65: Open without defer Close
	if err != nil {
		return 0, err
	}
	st, err := f.Stat()
	if cerr := f.Close(); cerr != nil {
		return 0, cerr
	}
	if err != nil {
		return 0, err
	}
	return st.Size(), nil
}

// Pop removes k and returns its value, or reports that it is missing.
func (s *Store) Pop(k string) (int, bool) {
	s.mu.Lock() // UP-65: Lock still held at the early return
	v, ok := s.m[k]
	if !ok {
		return 0, false
	}
	delete(s.m, k)
	s.mu.Unlock()
	return v, true
}
