package up084

import "sync"

// Stats counts events under a lock.
type Stats struct {
	mu       sync.Mutex
	counters map[string]int
}

// Snapshot returns the counters.
func (s *Stats) Snapshot() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.counters // UP-84: the caller reads the map after the unlock
}
