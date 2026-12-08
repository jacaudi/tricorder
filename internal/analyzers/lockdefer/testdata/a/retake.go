package a

// A deferred Lock registered after the deferred unlock runs before it (last
// in, first out), also when the explicit unlock comes after it.

func (s *store) deferLockThenUnlock() {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer s.mu.Lock()
	s.mu.Unlock()
	s.m = nil
}

func (s *store) deferLockLiteralThenUnlock() {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer func() { s.mu.Lock() }() // want `^s.mu.Lock has no matching Unlock in this block; call defer s.mu.Unlock\(\) right after it \(a deferred unlock runs when the function returns, not where the unlock is now, and also on panic\) \(Uber: defer to clean up\)$`
	s.mu.Unlock()
}

func (c *cache) deferRLockThenRUnlock(ok bool) int {
	c.rw.RLock()
	defer c.rw.RUnlock()
	if ok {
		return len(c.m)
	}
	defer c.rw.RLock()
	c.rw.RUnlock()
	c.rw.Lock()
	defer c.rw.Unlock()
	c.m = nil
	return 0
}

// One registered before the deferred unlock runs after it: the deferred
// unlock runs first, on the unlocked lock.

func (s *store) deferLockBeforeDeferUnlock() {
	s.mu.Lock() // want `^s.mu.Lock is unlocked on line 42 while the Unlock deferred on line 41 is still pending;`
	defer s.mu.Lock()
	defer s.mu.Unlock()
	s.mu.Unlock()
}

// A deferred write Lock does not take back a read lock: it runs first, and
// the deferred RUnlock then runs on a lock not held for reading.

func (c *cache) deferLockForReadLock() {
	c.rw.RLock() // want `^c.rw.RLock is unlocked on line 51 while the RUnlock deferred on line 50 is still pending;`
	defer c.rw.RUnlock()
	c.rw.RUnlock()
	defer c.rw.Lock()
}

// A deferred Lock of another lock takes nothing back; a re-Lock after the
// unlock leaves the deferred Lock still to run first.

func (p *pair) deferOtherLock() {
	p.a.Lock() // want `^p.a.Lock is unlocked on line 62 while the Unlock deferred on line 60 is still pending; at return the deferred Unlock runs on an unlocked mutex \(sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock"\)$`
	defer p.a.Unlock()
	defer p.b.Lock()
	p.a.Unlock()
}

func (s *store) deferLockUnlockRelockUnlock() {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer s.mu.Lock()
	s.mu.Unlock()
	s.m = nil
	s.mu.Lock()
	s.m = nil
	s.mu.Unlock()
}
