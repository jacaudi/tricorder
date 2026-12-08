package a

// An if/else chain ending in else, or a switch with default, whose every
// branch unlocks as a top-level statement, releases the lock.

func (s *store) ifElse(k string) int {
	s.mu.Lock()
	if v, ok := s.m[k]; ok {
		s.mu.Unlock()
		return v
	} else if k == "" {
		s.mu.Unlock()
	} else {
		delete(s.m, k)
		s.mu.Unlock()
	}
	return 0
}

func (s *store) switchDefault(k string, mode int) int {
	s.mu.Lock()
	switch mode {
	case 0:
		v := s.m[k]
		s.mu.Unlock()
		return v
	case 1:
		s.mu.Unlock()
	default:
		delete(s.m, k)
		s.mu.Unlock()
	}
	return 0
}

func (s *store) typeSwitchDefault(x any) int {
	s.mu.Lock()
	switch x := x.(type) {
	case string:
		v := s.m[x]
		s.mu.Unlock()
		return v
	default:
		s.mu.Unlock()
	}
	return 0
}

// An exit inside such a branch, before its unlock, holds the lock.

func (s *store) exitInBranch(k string, strict bool) int {
	s.mu.Lock() // want `still held at the return on line 55;`
	if v, ok := s.m[k]; ok {
		if strict {
			return v
		}
		s.mu.Unlock()
	} else {
		s.mu.Unlock()
	}
	return 0
}

// A branch that does not unlock, or a chain with no else or no default,
// leaves the lock held past the list.

func (s *store) ifWithoutElse(k string) {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	if _, ok := s.m[k]; ok {
		s.mu.Unlock()
	}
}

func (s *store) branchWithoutUnlock(k string) {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	if _, ok := s.m[k]; ok {
		s.mu.Unlock()
	} else {
		delete(s.m, k)
	}
}

func (s *store) switchWithoutDefault(mode int) {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	switch mode {
	case 0:
		s.mu.Unlock()
	case 1:
		s.mu.Unlock()
	}
}

func (s *store) nestedUnlock(k string) {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
	if _, ok := s.m[k]; ok {
		if k != "" {
			s.mu.Unlock()
		}
	} else {
		s.mu.Unlock()
	}
}

// commit f858dac: a label on the switch does not hide its branches.

func (s *store) labeledSwitch(mode int) {
	s.mu.Lock()
sw:
	switch mode {
	case 0:
		s.mu.Unlock()
		break sw
	default:
		s.mu.Unlock()
	}
}

func (s *store) labeledSwitchWithoutDefault(mode int) {
	s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block;`
sw:
	switch mode {
	case 0:
		s.mu.Unlock()
		break sw
	}
}

// Outside a loop, a deferred unlock in every branch releases the lock at
// function return.

func (s *store) deferEveryBranch(c bool) int {
	s.mu.Lock()
	if c {
		defer s.mu.Unlock()
	} else {
		defer s.mu.Unlock()
	}
	if s.m == nil {
		return 0
	}
	return len(s.m)
}

// A deferred unlock in a branch that then returns covers that return
// (issue #85).

func (s *store) deferInBranchThenReturn(c bool) int {
	s.mu.Lock()
	if c {
		defer s.mu.Unlock()
		return 1
	}
	s.mu.Unlock()
	return 0
}
