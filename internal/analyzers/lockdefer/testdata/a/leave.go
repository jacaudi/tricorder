package a

// A deferred unlock in a loop releases the lock when every path after it
// leaves the loop: a return, a panic, a break of the loop or of a statement
// around it, or a goto out of it. The defer runs at function return, before
// any next Lock.

func (s *store) findInLoop(keys []string) int {
	for _, k := range keys {
		if v, ok := s.m[k]; ok {
			s.mu.Lock()
			defer s.mu.Unlock()
			return v
		}
	}
	return 0
}

func (s *store) breakAfterDefer() {
	for {
		s.mu.Lock()
		defer s.mu.Unlock()
		break
	}
}

func (s *store) breakOuterAfterDefer(rows [][]string) {
outer:
	for range rows {
		for {
			s.mu.Lock()
			defer s.mu.Unlock()
			break outer
		}
	}
}

func (s *store) gotoOutAfterDefer() {
	for {
		s.mu.Lock()
		defer s.mu.Unlock()
		goto done
	}
done:
}

func (s *store) panicAfterDefer(keys []string) {
	for _, k := range keys {
		s.mu.Lock()
		defer s.mu.Unlock()
		for range keys { // a break or continue of a loop inside the tail stays in it
			if k == "" {
				continue
			}
			break
		}
		panic(k)
	}
}

// A path that reaches the end of the iteration, or a continue, holds the lock
// into the next Lock.

func (s *store) continueAfterDefer(keys []string) int {
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock is still held at the continue on line 69; move the locked section`
		defer s.mu.Unlock()
		if k == "" {
			continue
		}
		return s.m[k]
	}
	return 0
}

func (s *store) breakSwitchAfterDefer(mode int) {
	for {
		switch mode {
		case 0:
			s.mu.Lock() // want `^s.mu.Lock is still held at the break on line 82; move the locked section`
			defer s.mu.Unlock()
			break // leaves the switch, not the loop
		}
	}
}

func (s *store) gotoInLoopAfterDefer(c bool) {
	for {
		s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 92; move the locked section`
		defer s.mu.Unlock()
		if c {
			goto next
		}
		return
	next:
	}
}

func (s *store) exitBeforeDefer(keys []string) int {
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 103;`
		if k == "" {
			return 0
		}
		defer s.mu.Unlock()
		return s.m[k]
	}
	return 0
}

func (s *store) deferEndsBody(keys []string) {
	for range keys {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section`
		defer s.mu.Unlock()
	}
}
