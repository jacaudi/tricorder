package a

// #20: a goto to a label later in the checked list is not an exit when the
// statements from that label release the lock.

func (s *store) gotoUnlock(c bool) {
	s.mu.Lock()
	if c {
		goto out
	}
	s.m = nil
out:
	s.mu.Unlock()
}

func (s *store) gotoStackedLabel(c bool) {
	s.mu.Lock()
	if c {
		goto inner
	}
	s.m = nil
outer:
inner:
	s.mu.Unlock()
	goto outer
}

// A goto that skips the unlock, or whose label is followed by an exit
// before any unlock, holds the lock there.

func (s *store) gotoPastUnlock(c bool) int {
	s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 34;`
	if c {
		goto done
	}
	s.mu.Unlock()
done:
	return 0
}

func (s *store) gotoPastDefer(c bool) {
	s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 44;`
	if c {
		goto out
	}
	defer s.mu.Unlock()
out:
	s.m = nil
}

// A defer in a bare block runs when the function returns, like any defer.

func (s *store) nestedDefer() int {
	s.mu.Lock()
	{
		defer s.mu.Unlock()
	}
	if s.m == nil {
		return 0
	}
	return len(s.m)
}

func (s *store) bareBlockUnlock() {
	s.mu.Lock()
	{
		{
			s.mu.Unlock()
		}
	}
	s.m = nil
}

// An exit before the defer in the block holds the lock, and a defer in an if,
// for or switch body runs on some paths only.

func (s *store) nestedDeferTooLate() int {
	s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 81;`
	{
		if s.m == nil {
			return 0
		}
		defer s.mu.Unlock()
	}
	return len(s.m)
}

func (s *store) deferInIf(c bool) {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	if c {
		defer s.mu.Unlock()
	}
}

func (s *store) deferInSwitch(n int) {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	switch n {
	case 1:
		defer s.mu.Unlock()
	}
}

func (s *store) deferInFor(n int) {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	for range n {
		defer s.mu.Unlock()
	}
}
