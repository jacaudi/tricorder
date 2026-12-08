package a

import (
	"os"
	"sync"
)

// An explicit unlock while the deferred unlock is pending, with no Lock
// before the deferred one runs, leaves it to run on an unlocked lock at
// return (issue #126).

func (s *store) unlockThenReturn() {
	s.mu.Lock() // want `^s.mu.Lock is unlocked on line 15 while the Unlock deferred on line 14 is still pending; at return the deferred Unlock runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	defer s.mu.Unlock()
	s.mu.Unlock()
	return
}

func (s *store) unlockThenEnd() {
	s.mu.Lock() // want `^s.mu.Lock is unlocked on line 22 while the Unlock deferred on line 21 is still pending; at return the deferred Unlock runs on an unlocked mutex`
	defer s.mu.Unlock()
	s.mu.Unlock()
}

func (c *cache) runlockThenReturn() int {
	c.rw.RLock() // want `^c.rw.RLock is unlocked on line 28 while the RUnlock deferred on line 27 is still pending; at return the deferred RUnlock runs on a lock that is not held \(sync.RWMutex.RUnlock: "It is a run-time error if rw is not locked for reading on entry to RUnlock"\)$`
	defer c.rw.RUnlock()
	c.rw.RUnlock()
	return len(c.m)
}

func (s *store) unlockInBranch(c bool) int {
	s.mu.Lock() // want `^s.mu.Lock is unlocked on line 36 while the Unlock deferred on line 34 is still pending;`
	defer s.mu.Unlock()
	if c {
		s.mu.Unlock()
	}
	return len(s.m)
}

func lockerUnlock(l sync.Locker) {
	l.Lock() // want `^l.Lock is unlocked on line 44 while the Unlock deferred on line 43 is still pending; at return the deferred Unlock runs on a lock that is not held$`
	defer l.Unlock()
	l.Unlock()
}

// Each pass of a loop or a goto back adds a deferred unlock and leaves the
// lock unlocked: at return they all run.

func (s *store) unlockInLoop(n int) {
	for range n {
		s.mu.Lock() // want `^s.mu.Lock is unlocked on line 54 while the Unlock deferred on line 53 is still pending;`
		defer s.mu.Unlock()
		s.mu.Unlock()
	}
}

func (s *store) unlockThenGotoBack(c bool) {
again:
	s.mu.Lock() // want `^s.mu.Lock is unlocked on line 64 while the Unlock deferred on line 61 is still pending;`
	defer s.mu.Unlock()
	if c {
		c = false
		s.mu.Unlock()
		goto again
	}
}

func (s *store) unlockInBareBlock(n int) {
	for range n {
		{
			s.mu.Lock() // want `^s.mu.Lock is unlocked on line 74 while the Unlock deferred on line 73 is still pending;`
			defer s.mu.Unlock()
			s.mu.Unlock()
		}
		s.m = nil
	}
}

// A Lock again after the unlock in a loop is held into the next pass: the
// deferred unlock runs only at return, so the next Lock blocks.

func (s *store) unlockRelockInLoop() {
	for {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure`
		defer s.mu.Unlock()
		s.mu.Unlock()
		s.mu.Lock()
	}
}

// A Lock again before the exit rebalances it; a process exit runs no
// deferred call; an unlock of another lock does not release this one.

func (s *store) unlockWaitRelock(ch <-chan int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mu.Unlock()
	<-ch
	s.mu.Lock()
	return
}

func (s *store) unlockThenExit() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mu.Unlock()
	os.Exit(1)
}

func (p *pair) unlockOther() {
	p.a.Lock()
	defer p.a.Unlock()
	p.b.Unlock()
	return
}

// One report per Lock: a lock held at an exit, then a deferred unlock
// registered twice, come first.

func (s *store) heldAndUnlocked(c bool) {
	s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 128;`
	if c {
		defer s.mu.Unlock()
		s.mu.Unlock()
		return
	}
	return
}

func (s *store) deferTwiceAndUnlocked() {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 133 and 135\)`
	defer s.mu.Unlock()
	s.mu.Unlock()
	defer s.mu.Unlock()
}

// Of two unlocks that reach an exit, the report names the first.

func (s *store) unlockTwoPaths(c bool) {
	s.mu.Lock() // want `^s.mu.Lock is unlocked on line 144 while the Unlock deferred on line 142 is still pending;`
	defer s.mu.Unlock()
	if c {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
}

// A deferred Lock registered after the unlock runs before the pending
// deferred unlock (deferred calls run last in, first out): it takes the
// lock back (crypto/tls Config.ticketKeys).

func (c *cache) unlockDeferRLock(ok bool) int {
	c.rw.RLock()
	defer c.rw.RUnlock()
	if ok {
		return len(c.m)
	}
	c.rw.RUnlock()
	defer c.rw.RLock()
	c.rw.Lock()
	defer c.rw.Unlock()
	c.m = nil
	return 0
}

// So does a deferred literal that only locks again; its Lock is checked on
// its own.

func (s *store) unlockDeferLockLiteral() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mu.Unlock()
	defer func() { s.mu.Lock() }() // want `^s.mu.Lock has no matching Unlock in this block; call defer s.mu.Unlock\(\) right after it \(a deferred unlock runs when the function returns, not where the unlock is now, and also on panic\) \(Uber: defer to clean up\)$`
}

// A deferred literal that unlocks before it locks again runs first and
// unlocks the unlocked lock: it takes nothing back.

func (s *store) unlockDeferRelockingLiteral(ch <-chan int) {
	s.mu.Lock() // want `^s.mu.Lock is unlocked on line 184 while the Unlock deferred on line 183 is still pending; at return the deferred Unlock runs on an unlocked mutex`
	defer s.mu.Unlock()
	s.mu.Unlock()
	defer func() {
		s.mu.Unlock()
		<-ch
		s.mu.Lock()
	}()
}
