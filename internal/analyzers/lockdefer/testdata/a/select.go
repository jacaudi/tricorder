package a

// A select whose every clause unlocks as a top-level statement releases the
// lock: exactly one clause runs.

func (s *store) selectDefault(ch <-chan int) int {
	s.mu.Lock()
	select {
	case v := <-ch:
		s.mu.Unlock()
		return v
	default:
		s.mu.Unlock()
	}
	return 0
}

func (s *store) selectBlocking(a, b <-chan int) {
	s.mu.Lock()
	select {
	case <-a:
		s.mu.Unlock()
	case <-b:
		s.mu.Unlock()
	}
}

// A clause that does not unlock, or a select with no clause, does not.

func (s *store) selectPartial(a, b <-chan int) {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	select {
	case <-a:
		s.mu.Unlock()
	case <-b:
	}
}

func (s *store) selectEmpty() {
	s.mu.Lock() // want `^s.mu.Lock is held for good on a path that never returns \(a for with no way out, or select \{\}\); call s.mu.Unlock\(\) before that path loops or parks`
	select {}
}

// A labeled Lock is checked like any other.

func (s *store) labeledReturn(k string) int {
	n := 0
top:
	s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 51;`
	if k == "" {
		return n
	}
	s.mu.Unlock()
	if n++; n < 3 {
		goto top
	}
	return n
}

func (s *store) labeledGoto(k string) {
again:
	s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 64;`
	if _, ok := s.m[k]; !ok {
		goto again
	}
	s.mu.Unlock()
}

// A lock held where its path never ends is reported, also when another path
// releases it (issue #85).

func (s *store) spinLocked() {
	s.mu.Lock() // want `^s.mu.Lock is held for good on a path that never returns \(a for with no way out, or select \{\}\); call s.mu.Unlock\(\) before that path loops or parks`
	for {
		s.m = nil
	}
}

func (s *store) parkInBranch(c bool) {
	s.mu.Lock() // want `^s.mu.Lock is held for good on a path that never returns \(a for with no way out, or select \{\}\); call s.mu.Unlock\(\) before that path loops or parks`
	if c {
		select {}
	}
	s.mu.Unlock()
}

func (s *store) spinInBranch(c bool) {
	s.mu.Lock() // want `^s.mu.Lock is held for good on a path that never returns \(a for with no way out, or select \{\}\); call s.mu.Unlock\(\) before that path loops or parks`
	if c {
		for {
		}
	}
	s.mu.Unlock()
}

// A Lock in a select's default clause that parks right after is never
// released.

func (s *store) lockInDefaultThenPark(ch <-chan int) {
	select {
	case <-ch:
		s.m = nil
	default:
		s.mu.Lock() // want `^s.mu.Lock is held for good on a path that never returns \(a for with no way out, or select \{\}\); call s.mu.Unlock\(\) before that path loops or parks`
		select {}
	}
}

func (s *store) serveUnlessRunning(running bool) {
	s.mu.Lock() // want `^s.mu.Lock is held for good on a path that never returns \(a for with no way out, or select \{\}\); call s.mu.Unlock\(\) before that path loops or parks`
	if running {
		s.mu.Unlock()
		return
	}
	for {
		s.m = nil
	}
}

func (s *store) parkUnlessRunning(running bool) {
	s.mu.Lock() // want `^s.mu.Lock is held for good on a path that never returns \(a for with no way out, or select \{\}\); call s.mu.Unlock\(\) before that path loops or parks`
	if running {
		s.mu.Unlock()
		return
	}
	select {}
}
