package a

import "sync"

// sync.RWMutex's Lock and RLock, a promoted Lock, sync.Locker and a type
// parameter constrained by it are all locks.

type cache struct {
	rw sync.RWMutex
	m  map[string]int
}

func (c *cache) get(k string) (int, bool) {
	c.rw.RLock() // want `^c.rw.RLock is still held at the return on line 17; call defer c.rw.RUnlock\(\) right after it`
	v, ok := c.m[k]
	if !ok {
		return 0, false
	}
	c.rw.RUnlock()
	return v, true
}

func (c *cache) set(k string, v int) {
	c.rw.Lock() // want `^c.rw.Lock has no matching Unlock in this block; call defer c.rw.Unlock\(\) right after it`
	c.m[k] = v
}

func (c *cache) mismatched(k string) {
	c.rw.RLock() // want `^c.rw.RLock has no matching RUnlock in this block;`
	delete(c.m, k)
	c.rw.Unlock()
}

func (c *cache) readThenWrite(k string) {
	c.rw.RLock()
	_, ok := c.m[k]
	c.rw.RUnlock()
	if !ok {
		c.rw.Lock()
		c.m[k] = 0
		c.rw.Unlock()
	}
}

type counter struct {
	sync.Mutex
	n int
}

func (c *counter) inc() {
	c.Lock() // want `^c.Lock has no matching Unlock in this block;`
	c.n++
}

func withLocker(l sync.Locker, fn func() bool) {
	l.Lock() // want `^l.Lock is still held at the return on line 58;`
	if !fn() {
		return
	}
	l.Unlock()
}

func withParam[L sync.Locker](l L, fn func()) {
	l.Lock() // want `^l.Lock has no matching Unlock in this block;`
	fn()
}

// Straight-line sections are not reported (D180).

func (c *cache) straight(k string) int {
	c.rw.RLock()
	v := c.m[k]
	c.rw.RUnlock()
	return v
}

func lockerStraight(l sync.Locker, fn func()) {
	l.Lock()
	fn()
	l.Unlock()
}
