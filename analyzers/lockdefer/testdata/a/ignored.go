package a

import "sync"

// Straight-line Lock … Unlock with no exit between is not reported (D180).

func (s *store) get(k string) int {
	s.mu.Lock()
	v := s.m[k]
	s.mu.Unlock()
	return v
}

func (s *store) twoSections(a, b string) int {
	s.mu.Lock()
	x := s.m[a]
	s.mu.Unlock()
	s.mu.Lock()
	y := s.m[b]
	s.mu.Unlock()
	return x + y
}

// A lock reached through a call is skipped: its unlock can't be matched.

func (s *store) self() *store { return s }

func (s *store) throughCall(k string) int {
	s.self().mu.Lock()
	if k == "" {
		return 0
	}
	return s.m[k]
}

func (c *cache) readLocker(k string) int {
	c.rw.RLocker().Lock()
	return c.m[k]
}

// Lock methods of other types are not sync locks.

type gate struct{ open bool }

func (g *gate) Lock()   { g.open = false }
func (g *gate) Unlock() { g.open = true }

func useGate(g *gate, fn func() bool) {
	g.Lock()
	if fn() {
		return
	}
	g.Unlock()
}

// Only an expression statement is a lock: a method value is not.

func lockValue(mu *sync.Mutex) {
	lock := mu.Lock
	lock()
}
