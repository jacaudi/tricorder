package fixture

import "sync"

// mutexfieldRegistry shares its lock by pointer; mutexfield wants a value.
type mutexfieldRegistry struct {
	mu    *sync.Mutex
	names []string
}
