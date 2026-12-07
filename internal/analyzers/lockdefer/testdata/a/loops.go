package a

// In a loop, the advice is to move the locked section into a function.

func (s *store) lockEach(keys []string) {
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\) \(a defer directly in the loop would hold the lock until the function returns\) \(Uber: defer to clean up\)$`
		delete(s.m, k)
	}
}

func (s *store) lockFor(n int) {
	for i := 0; i < n; i++ {
		if i%2 == 0 {
			s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section`
		}
	}
}

// A function literal is not in the loop that encloses it.

func (s *store) closureInLoop(keys []string) {
	for _, k := range keys {
		func() {
			s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 27; call defer s.mu.Unlock\(\) right after it`
			if k == "" {
				return
			}
			delete(s.m, k)
			s.mu.Unlock()
		}()
	}
}

// A break or continue whose target is inside the checked range, and an exit
// inside a function literal, are not exits.

func (s *store) innerBranches(rows [][]string) int {
	n := 0
	s.mu.Lock()
	for _, row := range rows {
		for _, k := range row {
			if k == "" {
				continue
			}
			if k == "stop" {
				break
			}
			n += s.m[k]
		}
		switch len(row) {
		case 0:
			fallthrough
		case 1:
			break
		}
		select {
		default:
			break
		}
	}
	s.mu.Unlock()
	return n
}

func (s *store) innerLabel(rows [][]string) int {
	n := 0
	s.mu.Lock()
outer:
	for _, row := range rows {
		for _, k := range row {
			if k == "" {
				continue outer
			}
			if k == "stop" {
				break outer
			}
			n += s.m[k]
		}
	}
	s.mu.Unlock()
	return n
}

func (s *store) exitInLiteral(keys []string) {
	s.mu.Lock()
	each(keys, func(k string) {
		if k == "" {
			return
		}
		panic(k)
	})
	s.mu.Unlock()
}

func each(keys []string, fn func(string)) {
	for _, k := range keys {
		fn(k)
	}
}

// An exit preceded by the unlock in its own list is not held.

func (s *store) unlockBeforeExit(keys []string) int {
	n := 0
	for _, k := range keys {
		s.mu.Lock()
		if _, ok := s.m[k]; !ok {
			s.mu.Unlock()
			continue
		}
		n++
		s.mu.Unlock()
	}
	return n
}

func (s *store) unlockInSelectCase(ch <-chan int) int {
	s.mu.Lock()
	select {
	case v := <-ch:
		s.mu.Unlock()
		return v
	default:
	}
	s.mu.Unlock()
	return 0
}

// An unlabeled break leaves the switch it is in, outside any loop; a
// continue in a switch leaves the loop around it.

func (s *store) breakInSwitch(mode int) {
	s.mu.Lock()
	switch mode {
	case 1:
		break
	}
	s.mu.Unlock()
}

func (s *store) continueInSwitch(keys []string) {
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock is still held at the continue on line 147;`
		switch k {
		case "":
			continue
		}
		delete(s.m, k)
		s.mu.Unlock()
	}
}

// In a loop, a deferred unlock is not a release, alone or in every branch:
// it runs when the function returns, so the next iteration's Lock blocks.

func (s *store) deferEveryBranchInLoop(c bool) {
	for range 3 {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\)`
		if c {
			defer s.mu.Unlock()
		} else {
			defer s.mu.Unlock()
		}
	}
}

func (s *store) deferInLoop(keys []string) {
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\)`
		defer s.mu.Unlock()
		delete(s.m, k)
	}
}

// An unlock inside a loop counts on its path: the loop is left only by the
// unlock and its return (issue #85).

func (s *store) waitLoop(ready func() bool) {
	s.mu.Lock()
	for {
		if ready() {
			s.mu.Unlock()
			return
		}
		s.m = nil
	}
}
