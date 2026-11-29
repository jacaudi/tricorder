package a

// A map type.
type Set map[string]bool

func (s *Set) Has(k string) bool { return (*s)[k] } // want `^Set is a map type; its methods don't need a pointer receiver, because the value already refers to shared data; use a value receiver \(Go code review comments: receiver type\)$`

// Once per type: only the first pointer method in source order, after any
// value method.
type counts map[string]int

func (c counts) Len() int { return len(c) }

func (c *counts) Add(k string) { (*c)[k]++ } // want `^counts is a map type;`

func (c *counts) Get(k string) int { return (*c)[k] }

// A channel type and a function type.
type queue chan int

func (q *queue) Push(v int) { *q <- v } // want `^queue is a chan type;`

type handler func()

func (h *handler) Call() { (*h)() } // want `^handler is a func type;`

// An unnamed receiver.
type flags map[string]string

func (*flags) Name() string { return "flags" } // want `^flags is a map type;`

// The underlying type through another named type, and a generic type.
type base map[string]int

type derived base

func (d *derived) Keys() int { return len(*d) } // want `^derived is a map type;`

type Cache[K comparable, V any] map[K]V

func (c *Cache[K, V]) Get(k K) V { return (*c)[k] } // want `^Cache is a map type;`

// Assigning through a *T that is not the receiver does not count: a
// parameter of another function, or a function literal's own parameter that
// shadows the receiver.
type index map[string]int

func (i *index) Lookup(k string) int { return (*i)[k] } // want `^index is a map type;`

func reset(i *index) { *i = nil }

func (i *index) shadowed() {
	func(i *index) { *i = nil }(nil)
}

// A method declared through an alias belongs to the aliased type.
type pairs map[string]string

type pairsAlias = pairs

func (p *pairsAlias) First() string { return (*p)[""] } // want `^pairs is a map type;`

// Comparing the receiver with nil and calling its methods do not pass it on.
type registry map[string]int

func (r *registry) Lookup(k string) int { // want `^registry is a map type;`
	if r == nil || nil != (r) {
		return 0
	}
	return r.count(k)
}

func (r *registry) count(k string) int { return (*r)[k] }

// A method declared through an alias of a pointer (type P = *T) has a
// pointer receiver.
type pm map[string]int

type pmPtr = *pm

func (m pmPtr) Get(k string) int { return (*m)[k] } // want `^pm is a map type;`
