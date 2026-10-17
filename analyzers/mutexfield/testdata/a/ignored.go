package a

import (
	"sync"
	"sync/atomic"
)

// Value mutexes are what the rule asks for.
type values struct {
	mu  sync.Mutex
	rw  sync.RWMutex
	cnt int
}

// Embedded mutexes, value or pointer, are embeddedstructfieldcheck's and
// gocritic's.
type embedded struct {
	sync.Mutex
}

type embeddedPtr struct {
	*sync.RWMutex
}

// Other pointer types, other sync pointers, and containers of mutex
// pointers are not *sync.Mutex fields.
type others struct {
	wg    *sync.WaitGroup
	once  *sync.Once
	n     *atomic.Int64
	locks []*sync.Mutex
	byKey map[string]*sync.Mutex
	l     sync.Locker
}

// A defined type over sync.Mutex is not sync.Mutex.
type myMutex sync.Mutex

type defined struct {
	mu *myMutex
}

// A type parameter instantiated with *sync.Mutex is not a declared field type.
type generic[T any] struct {
	v T
}

var _ generic[*sync.Mutex]

// Parameters and variables of type *sync.Mutex are not fields.
func lockAll(mu *sync.Mutex) {
	var other *sync.Mutex = mu
	other.Lock()
	defer other.Unlock()
}
