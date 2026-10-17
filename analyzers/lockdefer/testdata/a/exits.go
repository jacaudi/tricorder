package a

import (
	"errors"
	"sync"
)

var errMissing = errors.New("missing")

type store struct {
	mu sync.Mutex
	m  map[string]int
}

// Each exit kind, held between the lock and its unlock.

func (s *store) pop(k string) (int, bool) {
	s.mu.Lock() // want `^s.mu.Lock is still held at the return on line 21; call defer s.mu.Unlock\(\) right after it \(a deferred unlock runs when the function returns, not where the unlock is now, and also on panic\) \(Uber: defer to clean up\)$`
	v, ok := s.m[k]
	if !ok {
		return 0, false
	}
	delete(s.m, k)
	s.mu.Unlock()
	return v, true
}

func (s *store) mustGet(k string) int {
	s.mu.Lock() // want `^s.mu.Lock is still held at the panic on line 32;`
	v, ok := s.m[k]
	if !ok {
		panic(errMissing)
	}
	s.mu.Unlock()
	return v
}

func (s *store) orZero(k string) (v int) {
	s.mu.Lock() // want `^s.mu.Lock is still held at the goto on line 41;`
	if _, ok := s.m[k]; !ok {
		goto done
	}
	v = s.m[k]
	s.mu.Unlock()
done:
	return v
}

// A break or continue leaving the checked range is an exit.

func (s *store) firstMissing(keys []string) string {
	var missing string
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock is still held at the break on line 58; move the locked section into a function or closure that calls defer s.mu.Unlock\(\) \(a defer directly in the loop would hold the lock until the function returns\) \(Uber: defer to clean up\)$`
		_, ok := s.m[k]
		if !ok {
			missing = k
			break
		}
		s.mu.Unlock()
	}
	return missing
}

func (s *store) count(keys []string) int {
	n := 0
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock is still held at the continue on line 70; move the locked section`
		if _, ok := s.m[k]; !ok {
			continue
		}
		n++
		s.mu.Unlock()
	}
	return n
}

func (s *store) labeled(rows [][]string) int {
	n := 0
rows:
	for _, row := range rows {
		s.mu.Lock() // want `still held at the continue on line 85;`
		for _, k := range row {
			if _, ok := s.m[k]; !ok {
				continue rows
			}
		}
		n++
		s.mu.Unlock()
	}
	return n
}

func (s *store) inSwitch(k string, mode int) int {
	v := 0
	switch mode {
	case 1:
		s.mu.Lock() // want `still held at the break on line 100;`
		if _, ok := s.m[k]; !ok {
			break
		}
		v = s.m[k]
		s.mu.Unlock()
	}
	return v
}

// The first exit is named, even when there is no unlock at all.

func (s *store) twoExits(k string) int {
	s.mu.Lock() // want `still held at the return on line 113;`
	if k == "" {
		return 0
	}
	if k == "x" {
		return 1
	}
	return s.m[k]
}

// An exit in a nested block before the unlock in that block is held.

func (s *store) nestedExit(k string, strict bool) int {
	s.mu.Lock() // want `still held at the return on line 127;`
	if _, ok := s.m[k]; !ok {
		if strict {
			return -1
		}
		s.mu.Unlock()
		return 0
	}
	v := s.m[k]
	s.mu.Unlock()
	return v
}

// An unlock in an enclosing list, between the exit's list and the lock's,
// that precedes the exit releases the lock on every path to it.

func (s *store) enclosingUnlock(k string, strict bool) error {
	s.mu.Lock()
	if _, ok := s.m[k]; !ok {
		s.mu.Unlock()
		if strict {
			return errMissing
		}
		return nil
	}
	s.mu.Unlock()
	return nil
}

func (s *store) deepUnlock(keys []string) int {
	s.mu.Lock()
	if len(keys) == 0 {
		s.mu.Unlock()
		for _, k := range keys {
			if k == "" {
				return -1
			}
		}
		return 0
	}
	s.mu.Unlock()
	return len(keys)
}

// An unlock in an enclosing list after the nested exit does not.

func (s *store) deepUnlockAfter(keys []string) int {
	s.mu.Lock() // want `still held at the return on line 175;`
	if len(keys) == 0 {
		for _, k := range keys {
			if k == "" {
				return -1
			}
		}
		s.mu.Unlock()
		return 0
	}
	s.mu.Unlock()
	return len(keys)
}

// A re-Lock after the enclosing unlock is a lock statement of its own, checked
// on its own.

func (s *store) relock(k string, strict bool) int {
	s.mu.Lock()
	if _, ok := s.m[k]; !ok {
		s.mu.Unlock()
		if strict {
			s.mu.Lock() // want `still held at the return on line 194;`
			return -1
		}
		return 0
	}
	s.mu.Unlock()
	return 1
}
