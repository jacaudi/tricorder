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
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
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
