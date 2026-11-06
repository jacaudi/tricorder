package a

import (
	"slices"
	"sync"
)

// Locked returns.

type ids []int

type store struct {
	mu    sync.Mutex
	items []string
	index map[string]int
	ids   ids
	count int
	inner struct{ items []string }
}

func (s *store) Items() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.items // want `^Items locks s\.mu but returns s\.items itself, so the caller reads the slice without the lock, racing with writers; return slices\.Clone\(s\.items\) \(Uber: copy slices and maps at boundaries\)$`
}

func (s *store) Index() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.index // want `^Index locks s\.mu but returns s\.index itself, so the caller reads the map without the lock, racing with writers; return maps\.Clone\(s\.index\) \(Uber: copy slices and maps at boundaries\)$`
}

// Each slice or map result is reported.
func (s *store) All() ([]string, int, map[string]int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.items, s.count, s.index // want `returns s\.items itself` `returns s\.index itself`
}

// A named slice type is a slice; slices.Clone keeps the type.
func (s *store) IDs() ids {
	s.mu.Lock()
	defer s.mu.Unlock()
	return (s.ids) // want `^IDs locks s\.mu but returns s\.ids itself, so the caller reads the slice without the lock, racing with writers; return slices\.Clone\(s\.ids\)`
}

// The lock need not be held at the return.
func (s *store) Unlocked() []string {
	s.mu.Lock()
	s.count++
	s.mu.Unlock()
	return s.items // want `^Unlocked locks s\.mu but returns s\.items itself`
}

// unexported methods are reported too.
func (s *store) items2() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.count == 0 {
		return nil
	}
	return s.items // want `^items2 locks s\.mu but returns s\.items itself`
}

// An embedded RWMutex, read-locked.
type cache struct {
	sync.RWMutex
	entries map[string]string
}

func (c *cache) Entries() map[string]string {
	c.RLock()
	defer c.RUnlock()
	return c.entries // want `^Entries locks c but returns c\.entries itself, so the caller reads the map without the lock`
}

// A mutex nested in a field.
type guarded struct {
	guard struct{ mu sync.RWMutex }
	ids   []int
}

func (g *guarded) IDs() []int {
	g.guard.mu.Lock()
	defer g.guard.mu.Unlock()
	return g.ids // want `^IDs locks g\.guard\.mu but returns g\.ids itself`
}

// A local named slices hides the package, so the advice says "a copy".
func (s *store) Shadowed() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	slices := len(s.items)
	_ = slices
	return s.items // want `^Shadowed locks s\.mu but returns s\.items itself, so the caller reads the slice without the lock, racing with writers; return a copy \(Uber: copy slices and maps at boundaries\)$`
}

// Not reported.

var global sync.Mutex

func (s *store) Raw() []string { return s.items } // no lock: judgement (Uber: "be wary")

func (s *store) Cloned() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.items)
}

func (s *store) Appended() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.items...)
}

func (s *store) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.count
}

func (s *store) Inner() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.inner.items
}

func (s *store) Other(o *store) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return o.items
}

func (s *store) Global() []string {
	global.Lock()
	defer global.Unlock()
	return s.items
}

func (s *store) LockInClosure() []string {
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.count++
	}()
	return s.items
}

func (s *store) ReturnInClosure() func() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return func() []string { return s.items }
}

func items(s *store) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.items
}

type locker struct {
	l  sync.Locker
	xs []int
}

func (k *locker) Xs() []int {
	k.l.Lock()
	defer k.l.Unlock()
	return k.xs
}
