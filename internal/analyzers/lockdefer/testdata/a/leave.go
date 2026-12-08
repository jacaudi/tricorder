package a

// A deferred unlock in a loop releases the lock when every path after it
// leaves every loop around the Lock in its function: a return, a call that
// never returns, a break of the outermost loop or of a statement around it,
// or a goto past it. The defer runs at function return, before any next Lock.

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
		s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 103; call defer s.mu.Unlock\(\) right after it`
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

// Issue #15: the defer runs at function return, so a path after it must leave
// every loop around the Lock, not just the innermost.

func (s *store) breakInnerAfterDefer(rows [][]string) {
	for range rows {
		for {
			s.mu.Lock() // want `^s.mu.Lock is still held at the break on line 126; move the locked section`
			defer s.mu.Unlock()
			break // leaves the inner loop only
		}
	}
}

func (s *store) gotoInOuterAfterDefer(rows [][]string) {
	for range rows {
		for {
			s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 136; move the locked section`
			defer s.mu.Unlock()
			goto next
		}
	next:
	}
}

func (s *store) returnFromInnerAfterDefer(rows [][]string) int {
	for _, row := range rows {
		for _, k := range row {
			s.mu.Lock()
			defer s.mu.Unlock()
			return s.m[k]
		}
	}
	return 0
}

// An if/else chain ending in else, or a switch with default, leaves the loop
// when every branch does.

func (s *store) ifElseAfterDefer(keys []string, c bool) int {
	for _, k := range keys {
		s.mu.Lock()
		defer s.mu.Unlock()
		if c {
			return s.m[k]
		} else {
			return 0
		}
	}
	return 0
}

func (s *store) switchAfterDefer(keys []string) int {
	for _, k := range keys {
		s.mu.Lock()
		defer s.mu.Unlock()
		switch k {
		case "":
			return 0
		default:
			return s.m[k]
		}
	}
	return 0
}

func (s *store) ifNoElseAfterDefer(keys []string) {
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\)`
		defer s.mu.Unlock()
		if k == "" {
			return
		}
	}
}

func (s *store) ifElseFallsThroughAfterDefer(keys []string) {
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\)`
		defer s.mu.Unlock()
		if k == "" {
			return
		} else {
			delete(s.m, k)
		}
	}
}

// A break of a trailing switch or select lands after it, still in the loop
// (Go spec, "Terminating statements").

func (s *store) breakTrailingSwitch(x int, c bool) {
	for {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\)`
		defer s.mu.Unlock()
		switch x {
		case 0:
			if c {
				break
			}
			return
		default:
			return
		}
	}
}

func (s *store) breakTrailingSelect(done <-chan struct{}, ch <-chan *int) {
	for {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\)`
		defer s.mu.Unlock()
		select {
		case <-done:
			return
		case v := <-ch:
			if v == nil {
				break
			}
			return
		}
	}
}

func (s *store) labeledBreakTrailingSwitch(x int, c bool) {
	for {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\)`
		defer s.mu.Unlock()
	sw:
		switch x {
		case 0:
			if c {
				break sw
			}
			return
		default:
			return
		}
	}
}

func (s *store) breakNestedSwitch(x int, c bool) {
	for {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\)`
		defer s.mu.Unlock()
		if c {
			switch x {
			case 0:
				if x == 0 {
					break
				}
				return
			default:
				return
			}
		} else {
			return
		}
	}
}

func (s *store) breakTrailingTypeSwitch(v any, c bool) {
	for {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\)`
		defer s.mu.Unlock()
		switch v.(type) {
		case int:
			if c {
				break
			}
			return
		default:
			return
		}
	}
}

// A fallthrough never leaves on its own; a clause ending in it leaves when
// the next clause does.

func (s *store) fallthroughAfterDefer(x int) {
	for {
		switch x {
		case 0:
			s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section`
			defer s.mu.Unlock()
			fallthrough
		case 1:
		}
	}
}

func (s *store) fallthroughToReturnNested(rows []int, x int) {
	for range rows {
		for {
			s.mu.Lock()
			defer s.mu.Unlock()
			switch x {
			case 0:
				fallthrough
			default:
				return
			}
		}
	}
}

func (s *store) fallthroughToReturn(x int) {
	for {
		s.mu.Lock()
		defer s.mu.Unlock()
		switch x {
		case 0:
			fallthrough
		default:
			return
		}
	}
}

// A goto to the outermost loop's own label, or to one before it, re-enters
// the loop.

func (s *store) gotoLoopLabelAfterDefer() {
retry:
	for {
		s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 344; move the locked section`
		defer s.mu.Unlock()
		goto retry
	}
}

// The outermost loop may be a for statement, stops at a function literal,
// and also judges the jumps before the tail's last statement.

func (s *store) breakInnerOfFor(rows []string) {
	for i := 0; i < 3; i++ {
		for range rows {
			s.mu.Lock() // want `^s.mu.Lock is still held at the break on line 356; move the locked section`
			defer s.mu.Unlock()
			break
		}
	}
}

func (s *store) loopInLiteralInLoop(rows [][]string) {
	for range rows {
		func() {
			for {
				s.mu.Lock()
				defer s.mu.Unlock()
				break
			}
		}()
	}
}

func (s *store) midBreakInner(rows [][]string, c bool) {
	for range rows {
		for {
			s.mu.Lock() // want `^s.mu.Lock is still held at the break on line 379; move the locked section`
			defer s.mu.Unlock()
			if c {
				break
			}
			return
		}
	}
}

// A parenthesised call that never returns leaves too.

func (s *store) parenPanicAfterDefer(keys []string) {
	for _, k := range keys {
		s.mu.Lock()
		defer s.mu.Unlock()
		(panic(k))
	}
}

// Issue #85: a jump that lands where every path returns, a return in a bare
// block, and a fallthrough to a clause that returns all leave the loop.

func (s *store) breakInnerThenReturn(rows [][]string) {
	for range rows {
		for {
			s.mu.Lock()
			defer s.mu.Unlock()
			break
		}
		return
	}
}

func (s *store) returnInBareBlock() {
	for {
		s.mu.Lock()
		defer s.mu.Unlock()
		{
			return
		}
	}
}

func (s *store) fallthroughToReturnTail(x int) {
	for {
		switch x {
		case 0:
			s.mu.Lock()
			defer s.mu.Unlock()
			fallthrough
		case 1:
			return
		}
	}
}
