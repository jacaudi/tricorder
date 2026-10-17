package a

import "encoding/json"

// Slices: append needs the pointer.
type list []int

func (l *list) Add(v int) { *l = append(*l, v) }

func (l *list) Len() int { return len(*l) }

// Struct types, and value receivers on reference types.
type point struct{ x int }

func (p *point) Move(d int) { p.x += d }

type tags map[string]string

func (t tags) Get(k string) string { return t[k] }

// A method of the type assigns through its receiver: lazy initialization,
// in another method than the one listed first.
type names map[string]int

func (n *names) Count(k string) int { return (*n)[k] }

func (n *names) Seen(k string) bool {
	if *n == nil {
		*n = make(names)
	}
	_, ok := (*n)[k]
	return ok
}

// A decoder replacing the whole value, in a multi-assignment.
type headers map[string]string

func (h *headers) Header(k string) string { return (*h)[k] }

func (h *headers) UnmarshalText(b []byte) error {
	var n int
	*h, n = headers{"raw": string(b)}, len(b)
	_ = n
	return nil
}

// Parenthesized, and inside a function literal of the method.
type hook func()

func (h *hook) Run() { (*h)() }

func (h *hook) Set(f func()) { (*h) = f }

type sink chan string

func (s *sink) Send(v string) { *s <- v }

func (s *sink) Reopen() {
	func() { *s = make(sink) }()
}

// A generated method assigns through the receiver.
type lateInit map[string]bool

func (n *lateInit) Has(k string) bool { return (*n)[k] }

// A range assigning to *r reassigns the receiver.
type pipe chan int

func (q *pipe) Drain(chs chan pipe) {
	for *q = range chs {
	}
}

// Passing the receiver on counts as a reassignment: the callee may assign
// through it, as a decoder does, and a value receiver would drop the decoded
// data (narrows design §7.6).
type decoded map[string]string

func (p *decoded) Get(k string) string { return (*p)[k] }

func (p *decoded) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, (*map[string]string)(p))
}

type row map[string]any

func (m *row) Scan(src any) error { return json.Unmarshal(src.([]byte), m) }

type cp map[string]int

func (c *cp) Reset() {
	p := c
	*p = nil
}

// Every method of the type counts, a generic type's and one declared through
// an alias included.
type gcache[K comparable, V any] map[K]V

func (g *gcache[K, V]) Get(k K) V { return (*g)[k] }

func (g *gcache[K, V]) Reset() { *g = nil }

type amap map[string]int

type amapAlias = amap

func (a *amap) Len() int { return len(*a) }

func (a *amapAlias) Reset() { *a = nil }
