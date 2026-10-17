package a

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
