package a

import (
	"log"
	"os"
)

// A deferred literal whose top-level unlock follows only statements that
// cannot leave it (an if, loop, switch, select, go or labeled statement that
// falls through) always unlocks: with a direct deferred unlock it is
// deferred twice (issue #139).

func (s *store) recoverThenUnlock() {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 15 and 23\): at return the second runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	defer func() {
		if r := recover(); r != nil {
			log.Print(r)
		}
		s.mu.Unlock()
	}()
	s.mu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
}

func (s *store) unlockAfterIf(c bool) {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 28 and 31\): at return the second runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	defer s.mu.Unlock()
	s.mu.Unlock()
	s.mu.Lock()
	defer func() {
		if c {
			s.m = nil
		}
		s.mu.Unlock()
	}()
}

func (s *store) unlockAfterLoop() {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 41 and 44\): at return the second runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	defer s.mu.Unlock()
	s.mu.Unlock()
	s.mu.Lock()
	defer func() {
		for k := range s.m {
			delete(s.m, k)
		}
		s.mu.Unlock()
	}()
}

func (s *store) unlockAfterSwitch(k int) {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 54 and 57\): at return the second runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	defer s.mu.Unlock()
	s.mu.Unlock()
	s.mu.Lock()
	defer func() {
		switch k {
		case 1:
			s.m = nil
		}
		s.mu.Unlock()
	}()
}

func (s *store) unlockAfterGo() {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 68 and 71\): at return the second runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	defer s.mu.Unlock()
	s.mu.Unlock()
	s.mu.Lock()
	defer func() {
		go log.Print("done")
		s.mu.Unlock()
	}()
}

func (s *store) unlockAfterLabeledLoop() {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 79 and 82\): at return the second runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	defer s.mu.Unlock()
	s.mu.Unlock()
	s.mu.Lock()
	defer func() {
	L:
		for {
			break L
		}
		s.mu.Unlock()
	}()
}

func (s *store) unlockAfterSelect(ch <-chan int) {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 93 and 96\): at return the second runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	defer s.mu.Unlock()
	s.mu.Unlock()
	s.mu.Lock()
	defer func() {
		select {
		case <-ch:
		default:
		}
		s.mu.Unlock()
	}()
}

// A return in a nested literal does not leave the deferred one.

func (s *store) unlockAfterNestedReturn() {
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 109 and 112\): at return the second runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	defer s.mu.Unlock()
	s.mu.Unlock()
	s.mu.Lock()
	defer func() {
		n := func() int { return len(s.m) }
		_ = n()
		s.mu.Unlock()
	}()
}

// Known miss: an if and else that both unlock, with no top-level unlock.

func (s *store) unlockInBothBranches(c bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mu.Unlock()
	s.mu.Lock()
	defer func() {
		if c {
			s.mu.Unlock()
		} else {
			s.mu.Unlock()
		}
	}()
}

// The flag idiom stays silent when the literal's unlock is not top-level
// (a switch), when a goto or a process exit before it may skip it, and with
// a recover-then-unlock literal for the second section.

func (s *store) flagSwitch() {
	s.mu.Lock()
	locked := true
	defer func() {
		switch {
		case locked:
			s.mu.Unlock()
		}
	}()
	s.mu.Unlock()
	locked = false
	s.mu.Lock()
	defer s.mu.Unlock()
}

func (s *store) flagGoto() {
	s.mu.Lock()
	locked := true
	defer func() {
		if !locked {
			goto done
		}
		s.mu.Unlock()
	done:
	}()
	s.mu.Unlock()
	locked = false
	s.mu.Lock()
	defer s.mu.Unlock()
}

func (s *store) flagExit() {
	s.mu.Lock()
	locked := true
	defer func() {
		if !locked {
			os.Exit(1)
		}
		s.mu.Unlock()
	}()
	s.mu.Unlock()
	locked = false
	s.mu.Lock()
	defer s.mu.Unlock()
}

func (s *store) flagThenRecoverLiteral() {
	s.mu.Lock()
	locked := true
	defer func() {
		if locked {
			s.mu.Unlock()
		}
	}()
	s.mu.Unlock()
	locked = false
	s.mu.Lock()
	defer func() {
		if r := recover(); r != nil {
			log.Print(r)
		}
		s.mu.Unlock()
	}()
}

// A return anywhere in a statement before the unlock may skip it, also when
// a statement follows the return in its loop.

func (s *store) returnInLoopBeforeUnlock(hooks []func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mu.Unlock()
	s.mu.Lock()
	defer func() {
		for _, h := range hooks {
			if h == nil {
				return
			}
			h()
		}
		s.mu.Unlock()
	}()
}
