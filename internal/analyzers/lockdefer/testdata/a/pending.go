package a

import (
	"runtime"
	"testing"
)

// Only a deferred x.Unlock() call is a pending deferred unlock for an
// explicit unlock: a deferred closure may skip its unlock or lock for itself
// first, and runs balanced (Go spec, Defer statements: the function value
// and parameters are evaluated at the defer, the body runs at return).

func (s *store) flagGuardedLiteral() {
	s.mu.Lock()
	locked := true
	defer func() {
		if locked {
			s.mu.Unlock()
		}
	}()
	s.m = nil
	s.mu.Unlock()
	locked = false
}

func (s *store) selfLockingLiteral() {
	s.mu.Lock()
	defer func() {
		s.mu.Lock()
		delete(s.m, "k")
		s.mu.Unlock()
	}()
	s.mu.Unlock()
}

// Known miss: a deferred closure that always unlocks is not counted either.

func (s *store) alwaysUnlockingLiteral() {
	s.mu.Lock()
	defer func() {
		s.m = nil
		s.mu.Unlock()
	}()
	s.mu.Unlock()
}

// A deferred Lock after the unlock takes the lock back on every path,
// also across a branch that loops back (the branch is in the region).

func (s *store) unlockDeferLockInLoop(n int, c bool) {
	for range n {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.mu.Unlock()
		if c {
			s.m = nil
		}
		defer s.mu.Lock()
	}
}

// A panic, runtime.Goexit or a test stop after the unlock runs the deferred
// unlock too.

func (s *store) unlockThenPanic() {
	s.mu.Lock() // want `^s.mu.Lock is unlocked on line 68 while the Unlock deferred on line 67 is still pending; at return the deferred Unlock runs on an unlocked mutex`
	defer s.mu.Unlock()
	s.mu.Unlock()
	panic("unlocked")
}

func (s *store) unlockThenGoexit() {
	s.mu.Lock() // want `^s.mu.Lock is unlocked on line 75 while the Unlock deferred on line 74 is still pending; at return the deferred Unlock runs on an unlocked mutex`
	defer s.mu.Unlock()
	s.mu.Unlock()
	runtime.Goexit()
}

func (s *store) unlockThenFailNow(t *testing.T) {
	s.mu.Lock() // want `^s.mu.Lock is unlocked on line 82 while the Unlock deferred on line 81 is still pending; at return the deferred Unlock runs on an unlocked mutex`
	defer s.mu.Unlock()
	s.mu.Unlock()
	t.FailNow()
}

// Of two unlocks in a row the report names the first: it released the lock.

func (s *store) unlockTwiceInARow() {
	s.mu.Lock() // want `^s.mu.Lock is unlocked on line 91 while the Unlock deferred on line 90 is still pending;`
	defer s.mu.Unlock()
	s.mu.Unlock()
	s.mu.Unlock()
}
