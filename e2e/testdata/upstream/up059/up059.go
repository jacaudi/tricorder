// Package up059 shows receiver-kind mistakes.
package up059

import "sync"

// Locked holds a lock.
type Locked struct {
	mu sync.Mutex
	n  int
}

// Get reads n.
func (l Locked) Get() int { return l.n } // UP-59: value receiver on a struct with a mutex

// Point is a coordinate.
type Point struct{ X int }

// Move shifts the point.
func (p Point) Move(d int) { p.X += d } // UP-59: value receiver on a mutating method

// Set is a string set.
type Set map[string]bool

// Has reports whether k is in s.
func (s *Set) Has(k string) bool { return (*s)[k] } // UP-59: pointer receiver on a map type

// Pair has two fields.
type Pair struct{ A, B int }

// Sum adds the fields.
func (p Pair) Sum() int { return p.A + p.B }

// Swap swaps the fields.
func (p *Pair) Swap() { p.A, p.B = p.B, p.A } // UP-59: mixed pointer and value receivers

// Use uses Locked so it is not dead code.
func Use(l *Locked) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.n
}
