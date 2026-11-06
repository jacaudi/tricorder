package a

import "sync"

// Below go1.21 there is no slices.Clone or maps.Clone to name.

type store struct {
	mu    sync.Mutex
	items []string
}

func (s *store) Items() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.items // want `^Items locks s\.mu but returns s\.items itself, so the caller reads the slice without the lock, racing with writers; return a copy \(Uber: copy slices and maps at boundaries\)$`
}

type Trip struct{ counts map[string]int }

func (t *Trip) SetCounts(c map[string]int) { t.counts = c } // want `^SetCounts stores the caller's map c in t\.counts, so later changes by the caller alter Trip; store a copy \(Uber: copy slices and maps at boundaries\)$`
