package a

import "sync"

// A named *sync.Mutex field.
type registry struct {
	mu    *sync.Mutex // want `^field mu is a \*sync.Mutex; use a value \(sync.Mutex\), whose zero value is ready, and pass the struct by pointer \(Uber: zero-value mutexes are valid\)$`
	names []string
}

// A *sync.RWMutex field, in an exported type.
type Cache struct {
	Lock *sync.RWMutex // want `^field Lock is a \*sync.RWMutex; use a value \(sync.RWMutex\), whose zero value is ready, and pass the struct by pointer \(Uber: zero-value mutexes are valid\)$`
	m    map[string]int
}

// Each name in a field list is reported.
type pair struct {
	a, b *sync.Mutex // want `field a is a \*sync.Mutex` `field b is a \*sync.Mutex`
}

// The field type is resolved through an alias.
type mutex = sync.Mutex

type aliased struct {
	mu *mutex // want `field mu is a \*sync.Mutex`
}

// An alias of the pointer type, generic or not, is resolved too.
type mutexPtr = *sync.Mutex

type ptrTo[T any] = *T

type pointerAliased struct {
	mu mutexPtr            // want `field mu is a \*sync.Mutex`
	rw ptrTo[sync.RWMutex] // want `field rw is a \*sync.RWMutex`
}

// Anonymous structs and local types are struct types too.
var global struct {
	mu *sync.Mutex // want `field mu is a \*sync.Mutex`
}

func local() {
	type state struct {
		mu *sync.RWMutex // want `field mu is a \*sync.RWMutex`
	}
	_ = state{}
}
