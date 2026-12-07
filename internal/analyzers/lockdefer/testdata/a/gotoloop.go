package a

// #13: a goto loop is a goto after the Lock back to a label at or before it.
// A deferred unlock releases the lock where every path after it leaves the
// loop, also by running past its last goto back.

func (s *store) retryThenDefer(c bool) {
retry:
	s.mu.Lock()
	if c {
		c = false
		s.mu.Unlock()
		goto retry
	}
	defer s.mu.Unlock()
	s.m = nil
}

// A break leaves a goto loop when it lands at or after the loop's end.

func (s *store) labeledForRestart(c, d bool, n int) {
again:
	for i := 0; i < n; i++ {
		if c {
			s.mu.Lock()
			defer s.mu.Unlock()
			break
		}
		if d {
			d = false
			goto again
		}
	}
}

func (s *store) gotoAroundFor(n int) {
again:
	n--
	for {
		s.mu.Lock() // want `^s.mu.Lock is still held at the break on line 42; move the locked section into a function or closure`
		defer s.mu.Unlock()
		break
	}
	if n > 0 {
		goto again
	}
}

// A goto loop inside a function literal, one inside a for, and a forward goto
// that lands inside the loop hold the lock.

func (s *store) gotoLoopInLit(c bool) {
	func() {
	again:
		s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 59; move the locked section into a function or closure`
		defer s.mu.Unlock()
		if c {
			c = false
			goto again
		}
	}()
}

func (s *store) gotoLoopInForNext(c bool, n int) {
	for i := range n {
	again:
		if c {
			s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 70; move the locked section into a function or closure`
			defer s.mu.Unlock()
			goto next
		}
		c = true
		goto again
	next:
		_ = i
	}
}

func (s *store) fwdInsideSpan(c, d, e, f bool) {
again:
	if c {
		s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 85; move the locked section into a function or closure`
		defer s.mu.Unlock()
		if d {
			goto out
		}
		return
	}
	c = true
	if e {
		goto again
	}
out:
	s.m = nil
	if f {
		f = false
		goto again
	}
}

// A goto before the Lock to the Lock's label makes no loop.

func (s *store) fwdToLockLabel(c bool) {
	if c {
		goto l
	}
l:
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m = nil
}

func (s *store) fwdToLockLabelReturn(c, d bool) {
	if c {
		goto l
	}
l:
	s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 120; call defer s.mu.Unlock\(\) right after it`
	if d {
		return
	}
	s.mu.Unlock()
}

// A forward goto out of nested bare blocks to a label in a block around them
// goes on after that block, and a chain of them passes on the lists around.

func (s *store) midLabelFwd(c bool, n int) {
	s.mu.Lock()
	{
		{
			if c {
				goto out
			}
		}
		n++
	out:
		n--
	}
	s.mu.Unlock()
}

func (s *store) chainMid(a, b bool) {
	s.mu.Lock()
	{
		{
			if a {
				goto l1
			}
		}
		s.m = nil
	l1:
		{
			if b {
				goto out
			}
		}
		s.mu.Unlock()
		return
	}
out:
	s.mu.Unlock()
}

// The scan after a block's end goes on through every block around it, keeps
// the lists around those, and stops at an exit the lock is held at.

func (s *store) twoLevelsOut(c bool, n int) {
	s.mu.Lock()
	{
		{
			if c {
				goto out
			}
			n++
		out:
			n--
		}
	}
	s.mu.Unlock()
}

func (s *store) continueWithOuter(a, b bool, n int) {
	s.mu.Lock()
	{
		{
			{
				if a {
					goto l1
				}
			}
			n++
		l1:
			n--
		}
		{
			if b {
				goto out
			}
		}
		s.mu.Unlock()
		return
	}
out:
	s.mu.Unlock()
}

func (s *store) exitInSuffix(c, d bool) {
	s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 212;`
	{
		if c {
			goto out
		}
		s.mu.Unlock()
		return
	out:
		if d {
			return
		}
	}
	s.mu.Unlock()
}

// Issue #85: shapes the AST matching misjudged. A forward goto that later
// jumps back still reaches the unlock, also to a label in a bare block or in
// an if; a goto past the last goto back that jumps back into the loop
// re-enters it with only the deferred unlock; a covered return does not
// hide the goto back after it.

func (s *store) fwdThenBackBlock(a bool, n int) {
	s.mu.Lock()
	if a {
		goto l2
	}
again:
	n--
l2:
	{
		if n > 0 {
			goto again
		}
	}
	s.mu.Unlock()
}

func (s *store) labelInIf(c bool, n int) {
	s.mu.Lock()
	if c {
	again:
		n--
		if n > 0 {
			goto again
		}
	}
	s.mu.Unlock()
}

func (s *store) reenterPastLastGoto(c, e bool) {
again:
	if c {
		s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 263; move the locked section`
		defer s.mu.Unlock()
		goto tail
	}
mid:
	c = true
	goto again
tail:
	if e {
		e = false
		goto mid
	}
}

func (s *store) returnThenGotoBack(c, d bool) {
again:
	s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 284; move the locked section`
	defer s.mu.Unlock()
	if c {
		return
	}
	if d {
		d = false
		goto again
	}
}
