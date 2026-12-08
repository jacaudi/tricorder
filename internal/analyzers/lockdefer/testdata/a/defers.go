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

// A deferred unlock registered while one is already pending for the same
// lock runs on an unlocked mutex at return (issue #85): a goto back runs
// the same defer again.

func (s *store) deferTwiceGoto(c bool) {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice: the defer on line 87 runs again after the goto on line 90; at return the second runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
again:
	defer s.mu.Unlock()
	if c {
		c = false
		goto again
	}
}

func (s *store) deferAfterRestore(ch <-chan int, c bool) {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 96 and 101\): at return the second runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	defer s.mu.Unlock()
	if c {
		s.mu.Unlock()
		<-ch
		s.mu.Lock()
		defer s.mu.Unlock()
	}
}

func (s *store) deferAfterRelock() {
	s.mu.Lock()
	s.mu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
}

// A Lock that does not restore one taken outside its list, taken between
// two deferred unlocks, does not cancel the first: at return both run with
// one lock held (issue #85).

func (s *store) deferAcrossRelock() {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 118 and 121\): at return the second runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	defer s.mu.Unlock()
	s.mu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
}

// A loop runs the same defer again; a deferred literal that unlocks and
// locks again leaves the lock held for the deferred unlock after it; a
// read lock's second deferred RUnlock runs on a lock that is not held.

func (s *store) deferTwiceFor(c bool) {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice: the defer on line 131 runs again in its loop; at return the second runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	for {
		defer s.mu.Unlock()
		if c {
			break
		}
	}
}

func (s *store) deferredUnlockRelock(ch <-chan int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer func() {
		s.mu.Unlock()
		<-ch
		s.mu.Lock()
	}()
	s.m = nil
}

func (c *cache) deferTwiceRLock(again bool) {
	c.rw.RLock() // want `^c.rw.RLock has its RUnlock deferred twice: the defer on line 152 runs again after the goto on line 155; at return the second runs on a lock that is not held \(sync.RWMutex.RUnlock: "It is a run-time error if rw is not locked for reading on entry to RUnlock"\)$`
retry:
	defer c.rw.RUnlock()
	if again {
		again = false
		goto retry
	}
}

// A pending deferred unlock counts across a re-Lock only when the lock was
// released before it: two read locks, each with its deferred RUnlock,
// balance (issue #85).

func (c *cache) recursiveRLock() {
	c.rw.RLock()
	defer c.rw.RUnlock()
	c.rw.RLock()
	defer c.rw.RUnlock()
}

// A relocking deferred literal registered first still counts as pending:
// the plain deferred unlock after it runs first, then the literal unlocks
// an unlocked mutex. A Lock only inside a literal nested in the deferred
// one does not lock again before the deferred unlock runs.

func (s *store) relockingLiteralFirst(ch <-chan int) {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 177 and 182\)`
	defer func() {
		s.mu.Unlock()
		<-ch
		s.mu.Lock()
	}()
	defer s.mu.Unlock()
	s.m = nil
}

func (s *store) lockInNestedLiteral() {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 188 and 189\)`
	defer s.mu.Unlock()
	defer func() {
		s.mu.Unlock()
		go func() {
			s.mu.Lock()
			s.mu.Unlock()
		}()
	}()
	s.m = nil
}

// asm has no body (an assembly function): it has no graph to build.
func asm()
