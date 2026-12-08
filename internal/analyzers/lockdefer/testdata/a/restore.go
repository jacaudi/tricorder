package a

// A re-Lock after an unlock in its own list, with no lock before that unlock,
// restores a lock taken outside the list (unlock before blocking, then lock
// again). It is not checked on its own: the outer lock owns what follows.

func (s *store) waitLocked(ch <-chan int) {
	s.mu.Unlock()
	<-ch
	s.mu.Lock()
}

func (s *store) restoreUnderDefer(ch <-chan int, k string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.m[k]; !ok {
		s.mu.Unlock()
		<-ch
		s.mu.Lock()
		if k == "" {
			return -1
		}
	}
	return s.m[k]
}

// An exit after the restore holds the outer lock.

func (s *store) restoreThenReturn(ch <-chan int, k string) int {
	s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 36;`
	if _, ok := s.m[k]; !ok {
		s.mu.Unlock()
		<-ch
		s.mu.Lock()
		if k == "" {
			return -1
		}
	}
	v := s.m[k]
	s.mu.Unlock()
	return v
}

// The nearest earlier unlock or lock in a list holding the exit decides: an
// unlock after the restore releases the lock again.

func (s *store) restoreThenUnlock(ch <-chan int, k string) int {
	s.mu.Lock()
	if _, ok := s.m[k]; !ok {
		s.mu.Unlock()
		<-ch
		s.mu.Lock()
		s.m[k] = 0
		s.mu.Unlock()
		return -1
	}
	v := s.m[k]
	s.mu.Unlock()
	return v
}

// A re-Lock after an earlier defer s.mu.Unlock() in its own list is released
// by that defer; advice to defer again would unlock twice and panic.

func (s *store) relockUnderSameListDefer(ch <-chan int, c bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mu.Unlock()
	<-ch
	s.mu.Lock()
	if c {
		return
	}
}

// A defer of another lock's unlock does not release this one.

func (s *store) relockUnderOtherDefer(other *store, ch <-chan int, c bool) {
	other.mu.Lock()
	defer other.mu.Unlock()
	s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 83;`
	if c {
		return
	}
	s.mu.Unlock()
}

// A Lock released before a later Lock of its receiver is checked on its own
// does not answer for that later Lock (issue #85): only the later Lock,
// restored in a branch or a loop and held at the return, is reported.

func (s *store) releasedThenRestored(ch <-chan int, c bool) {
	s.mu.Lock()
	<-ch
	s.mu.Unlock()
	s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 101; call defer s.mu.Unlock\(\) right after it`
	if c {
		s.mu.Unlock()
		<-ch
		s.mu.Lock()
		return
	}
	s.mu.Unlock()
}

func (s *store) releasedThenRestoredInLoop(ch <-chan int, keys []string) {
	s.mu.Lock()
	n := len(s.m)
	s.mu.Unlock()
	s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 118; call defer s.mu.Unlock\(\) right after it`
	for range keys {
		s.mu.Unlock()
		<-ch
		s.mu.Lock()
		n++
	}
	if n > 3 {
		return
	}
	s.mu.Unlock()
}

// The released first section owns no deferred unlock of a later one: only
// the Lock whose unlock is deferred in a loop, or deferred twice, reports.

func (s *store) releasedThenDeferInLoop(keys []string) int {
	s.mu.Lock()
	n := len(s.m)
	s.mu.Unlock()
	for range keys {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section`
		defer s.mu.Unlock()
		n++
	}
	return n
}

func (s *store) threeSections(ch <-chan int) {
	s.mu.Lock()
	<-ch
	s.mu.Unlock()
	s.mu.Lock() // want `^s.mu.Lock has its Unlock deferred twice \(lines 143 and 147\)`
	defer s.mu.Unlock()
	<-ch
	s.mu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
}
