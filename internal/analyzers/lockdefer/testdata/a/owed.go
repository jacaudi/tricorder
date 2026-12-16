package a

import (
	"os"
	"sync"
)

// A deferred unlock runs at return, whichever block registered it, so the
// debt of an unlock while it is pending goes on past the end of the Lock's
// list to the function's exits (issue #137).

var mu sync.Mutex

type S struct {
	mu sync.Mutex
	m  map[string]int
}

// Shape 1: the defer registered after the explicit unlock.

func F1() {
	mu.Lock() // want `^mu.Lock is unlocked before its Unlock is deferred on line 24; at return the deferred Unlock runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	mu.Unlock()
	defer mu.Unlock() // runs at return on an unlocked mutex
}

// Shape 2: a region nested in a block that falls into a return.

func F2(c bool) {
	if c {
		mu.Lock() // want `^mu.Lock is unlocked on line 33 while the Unlock deferred on line 32 is still pending; at return the deferred Unlock runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
		defer mu.Unlock()
		mu.Unlock()
	}
	return // the deferred Unlock runs here, on an unlocked mutex
}

// The shapes from the review of the #126 fix.

func (s *S) V1(n int) { // break out of the loop with the debt, then the function ends
	for range n {
		s.mu.Lock() // want `^s.mu.Lock is unlocked on line 44 while the Unlock deferred on line 43 is still pending;`
		defer s.mu.Unlock()
		s.mu.Unlock()
		break
	}
}

func (s *S) V2(k int) { // a region in a switch case, then the function ends
	switch k {
	case 1:
		s.mu.Lock() // want `^s.mu.Lock is unlocked on line 54 while the Unlock deferred on line 53 is still pending;`
		defer s.mu.Unlock()
		s.mu.Unlock()
	}
}

func (s *S) G1(n int) int { // labelled break out of the region to a return
outer:
	for range n {
		s.mu.Lock() // want `^s.mu.Lock is unlocked on line 64 while the Unlock deferred on line 62 is still pending;`
		defer s.mu.Unlock()
		for {
			s.mu.Unlock()
			break outer
		}
	}
	return len(s.m)
}

func (s *S) U1() { // the defer registered before the Lock
	defer s.mu.Unlock()
	s.mu.Lock() // want `^s.mu.Lock is unlocked on line 74 while the Unlock deferred on line 72 is still pending;`
	s.mu.Unlock()
}

// The debt goes on to a panic, which runs the deferred calls.

func (s *S) nestedThenPanic(c bool) {
	if c {
		s.mu.Lock() // want `^s.mu.Lock is unlocked on line 83 while the Unlock deferred on line 82 is still pending;`
		defer s.mu.Unlock()
		s.mu.Unlock()
	}
	panic("done")
}

// Silent: a Lock again after the region, or a process exit, before the
// function's exits; a deferred closure that may skip its unlock.

func (s *S) nestedThenRelock(c bool) {
	if c {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.mu.Unlock()
		s.m = nil
	}
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
}

func (s *S) nestedThenRestore(c bool, ch <-chan int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c {
		s.mu.Unlock()
		<-ch
		s.mu.Lock()
	}
}

func (s *S) nestedThenExit(c bool) {
	if c {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.mu.Unlock()
	}
	os.Exit(1)
}

func (s *S) breakThenExit(n int) {
	for range n {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.mu.Unlock()
		break
	}
	os.Exit(1)
}

func (s *S) deferAfterUnlockThenRelock() {
	s.mu.Lock()
	s.mu.Unlock()
	defer s.mu.Unlock()
	s.mu.Lock()
}

func (s *S) flagDeferAfterUnlock() {
	s.mu.Lock()
	s.mu.Unlock()
	locked := false
	defer func() {
		if locked {
			s.mu.Unlock()
		}
	}()
}

func (s *S) deferBeforeLockBalanced() {
	defer s.mu.Unlock()
	s.mu.Lock()
	s.m = nil
}

func (s *S) deferBeforeLockRelock(ch <-chan int) {
	defer s.mu.Unlock()
	s.mu.Lock()
	s.mu.Unlock()
	<-ch
	s.mu.Lock()
}

func (s *S) flagDeferBeforeLock() {
	locked := false
	defer func() {
		if locked {
			s.mu.Unlock()
		}
	}()
	s.mu.Lock()
	locked = true
	s.mu.Unlock()
	locked = false
}

// The nested form of a Lock again in the loop (issue #137's last comment):
// the trailing Lock is held into the next pass, where the inner Lock blocks
// on it (sync.Mutex.Lock).

func (s *S) nestedRelockInLoop(n int) {
	for range n {
		{
			s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure`
			defer s.mu.Unlock()
			s.mu.Unlock()
		}
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	}
}

// A Lock again under the pending deferred unlock is checked by the first
// Lock, which carries that unlock: it is reported once, at the first Lock.

func (s *S) unlockRelockUnlock(ch <-chan int) {
	s.mu.Lock() // want `^s.mu.Lock is unlocked on line 199 while the Unlock deferred on line 195 is still pending;`
	defer s.mu.Unlock()
	s.mu.Unlock()
	<-ch
	s.mu.Lock()
	s.mu.Unlock()
}

// The debt goes on through a loop after the region to the return.

func (s *S) nestedThenLoop(c bool, n int) {
	if c {
		s.mu.Lock() // want `^s.mu.Lock is unlocked on line 208 while the Unlock deferred on line 207 is still pending;`
		defer s.mu.Unlock()
		s.mu.Unlock()
	}
	for range n {
		s.m = nil
	}
}

// A parenthesised process exit ends the path too.

func (s *S) nestedThenParenExit(c bool) {
	if c {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.mu.Unlock()
	}
	(os.Exit(1))
}

// A second Lock after the region is checked on its own and owns what
// follows: the first Lock again after the region ends that path.

func (s *S) nestedThenTwoLocks(n int) {
	for range n {
		{
			s.mu.Lock()
			defer s.mu.Unlock()
			s.mu.Unlock()
		}
		s.mu.Lock()
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	}
}

// A Lock after a deferred unlock in its list, with no Lock before it there,
// gets the full check with that defer pending: held on a path back to the
// Lock, or deferred twice.

type W struct {
	mu sync.Mutex
}

func (s *W) W1(xs []int) {
	for range xs {
		defer s.mu.Unlock()
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\) \(a defer directly in the loop would hold the lock until the function returns\) \(Uber: defer to clean up\)$`
	}
}

func (s *W) W2() {
	defer s.mu.Unlock()
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 257 and 259\): at return the second runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	defer s.mu.Unlock()
}

func (s *W) W3(xs []int) {
	for range xs {
		locked := false
		defer func() {
			if locked {
				s.mu.Unlock()
			}
		}()
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\) \(a defer directly in the loop would hold the lock until the function returns\) \(Uber: defer to clean up\)$`
		locked = true
	}
}
