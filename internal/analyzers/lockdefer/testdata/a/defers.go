package a

import (
	"log"
	"sync"
)

// A defer of the unlock later in the same list, with no exit before it,
// satisfies the lock.

func (s *store) deferred(k string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if k == "" {
		return 0
	}
	return s.m[k]
}

func (s *store) deferredLater(k string) int {
	s.mu.Lock()
	v := s.m[k]
	defer s.mu.Unlock()
	if v == 0 {
		return -1
	}
	return v
}

func (s *store) deferredClosure(k string) int {
	s.mu.Lock()
	defer func() {
		if r := recover(); r != nil {
			log.Print(r)
		}
		s.mu.Unlock()
	}()
	if k == "" {
		panic("empty key")
	}
	return s.m[k]
}

// An exit before the defer holds the lock there.

func (s *store) deferTooLate(k string) int {
	s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 49;`
	if k == "" {
		return 0
	}
	defer s.mu.Unlock()
	return s.m[k]
}

// A defer of another lock's unlock, or of a closure that does not unlock,
// does not count.

type pair struct {
	a, b sync.Mutex
}

func (p *pair) wrongDefer() {
	p.a.Lock() // want `^p.a.Lock has no matching Unlock in this block; call defer p.a.Unlock\(\) right after it \(a deferred unlock runs when the function returns, not where the unlock is now, and also on panic\) \(Uber: defer to clean up\)$`
	defer p.b.Unlock()
}

func (s *store) closureWithoutUnlock() {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	defer func() { log.Print("done") }()
}

// An unlock in a literal nested inside the deferred one runs in another
// goroutine, not when the deferred literal runs.

func (s *store) deferredGoUnlock() {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	defer func() { go func() { s.mu.Unlock() }() }()
}
