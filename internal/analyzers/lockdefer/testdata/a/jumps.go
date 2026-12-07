package a

// commit bf2c1f0: a goto to a label later in the checked list is not an exit when the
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

// commit f858dac: a goto back to a label after the Lock (a goto loop) stays in the
// checked statements, which the check scans from that label on.

func (s *store) gotoLoop(c bool) {
	s.mu.Lock()
again:
	if c {
		c = false
		goto again
	}
	s.mu.Unlock()
}

func (s *store) gotoLoopEarlierLabel(n int) {
	s.mu.Lock()
again:
	n--
	if n > 0 {
		goto again
	}
	s.mu.Unlock()
}

// A goto loop with no unlock after it, or a goto back to the Lock itself,
// which locks again while held, still holds the lock.

func (s *store) gotoLoopNoUnlock(c bool) {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
again:
	if c {
		c = false
		goto again
	}
}

func (s *store) gotoRelock(c bool) {
again:
	s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 150; move the locked section into a function or closure that calls defer s.mu.Unlock\(\) \(a defer directly in the loop would hold the lock until the function returns\)`
	if c {
		c = false
		goto again
	}
	s.mu.Unlock()
}

// A labeled bare block is scanned like any other.

func (s *store) labeledBareBlockDefer() int {
	s.mu.Lock()
	goto l
l:
	{
		defer s.mu.Unlock()
	}
	return len(s.m)
}

// #13: a goto out of a bare block to a label of an enclosing list is a goto
// in that list: not an exit when it jumps back to a label after the Lock or
// ahead to statements that release the lock.

func (s *store) gotoOutOfBlock(c bool) {
	s.mu.Lock()
	{
		if c {
			goto out
		}
	}
	s.m = nil
out:
	s.mu.Unlock()
}

func (s *store) gotoBackOutOfBlock(n int) {
	s.mu.Lock()
again:
	n--
	{
		if n > 0 {
			goto again
		}
	}
	s.mu.Unlock()
}

// A goto out of a bare block past the unlock still holds the lock.

func (s *store) gotoOutOfBlockPastUnlock(c bool) int {
	s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 201;`
	{
		if c {
			goto done
		}
	}
	s.mu.Unlock()
done:
	return 0
}

// #13: a goto back to a label at or before the Lock makes a loop: a deferred
// unlock after the Lock runs at function return, so the next pass locks again
// while the lock is held.

func (s *store) gotoLoopDefer(c bool) {
again:
	s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 219; move the locked section into a function or closure`
	defer s.mu.Unlock()
	if c {
		c = false
		goto again
	}
}

func (s *store) gotoLoopDeferEarlierLabel(n int) {
again:
	n--
	s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 229; move the locked section into a function or closure`
	defer s.mu.Unlock()
	if n > 0 {
		goto again
	}
}

// A labeled Lock whose deferred unlock is followed by a return, a forward
// goto to a label that returns, or a goto back to a label after the defer
// releases the lock.

func (s *store) labeledLockDeferReturn(c bool) int {
	if c {
		goto again
	}
again:
	s.mu.Lock()
	defer s.mu.Unlock()
	if c {
		return 1
	}
	return 0
}

func (s *store) deferForwardGoto(c bool) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c {
		goto out
	}
	s.m = nil
out:
	return len(s.m)
}

func (s *store) gotoLoopAfterDefer(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
again:
	n--
	if n > 0 {
		goto again
	}
}
