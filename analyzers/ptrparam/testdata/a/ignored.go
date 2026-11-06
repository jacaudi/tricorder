package a

import (
	"fmt"
	"io"

	"a/ext"
)

// A nil check makes the pointer an optional value.
func orDefault(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// A write through the pointer makes it an out-parameter.
func reset(n *int) { *n = 0 }

func grow(n *int) { *n += 2 }

func bump(n *int) { *n++ }

func swap(a, b *int) { *a, *b = *b, *a }

func last(n *int) {
	for *n = range 3 {
	}
}

func lastValue(n *int) {
	for _, *n = range []int{1, 2} {
	}
}

// A use of p itself passes the pointer on.
func parse(s string, n *int) error {
	_, err := fmt.Sscan(s, n)
	return err
}

func identical(a, b *int) bool { return a == b }

func keep(n *int) *int { return n }

func copyOf(n *int) int {
	m := n
	return *m
}

// Taking the address of *p, explicitly or through a pointer method, hands
// the pointee on.
type level int

func (l *level) raise() { *l++ }

func addr(n *int) *int { return &*n }

func raiseAll(l *level) { (*l).raise() }

// Unused and unnamed parameters are unparam's.
func unused(s *string) {}

func blank(_ *string) {}

func unnamed(*string) {}

// Pointers to other types: gocritic's reference types and non-alias
// interfaces, structs and slices.
type config struct{ name string }

func refs(m *map[string]int, c *chan int, s *[]int, cfg *config) int {
	return len(*m) + len(*c) + len(*s) + len((*cfg).name)
}

func ifaces(r *io.Reader, e *error, s *fmt.Stringer) string {
	return fmt.Sprint(*r, *e, *s)
}

// Pointers to type parameters, through an alias too, whatever the
// constraint.
func param[T any, S ~string](t *T, s *S) (T, S) { return *t, *s }

func aliasedParam[T any](v T) T {
	type elem = T
	get := func(p *elem) T { return *p }
	return get(&v)
}

// A method whose signature an interface fixes: one of a directly imported
// package, or one of this package.
type store struct{}

var _ ext.Setter = store{}

func (store) Set(v *string) string { return *v }

type getter interface{ get(p *string) string }

func (store) get(p *string) string { return *p }

// A function used as a value has the signature its consumer dictates.
func byLen(a, b *string) int { return len(*a) - len(*b) }

func sortWith(less func(a, b *string) int) { _ = less }

func useByLen() { sortWith(byLen) }

func handlerFor(n *int) int { return *n }

var handler = handlerFor

// Function literals not bound to a local variable that is only called: passed,
// returned, stored in a field or a package-level variable, given a named
// function type, reassigned, or bound to a variable that is passed on, even
// when it is called first.
type reading func(p *int) int

type holder struct{ read func(p *int) int }

func literalsIgnored() any {
	sortWith(func(a, b *string) int { return len(*a) - len(*b) })
	h := holder{read: func(p *int) int { return *p }}
	var named reading = func(p *int) int { return *p }
	var assigned func(*int) int
	assigned = func(p *int) int { return *p }
	passed := func(p *int) int { return *p }
	both := func(p *int) int { return *p }
	n := 1
	_ = h.read(&n) + named(&n) + assigned(&n)
	_ = both(&n)
	h2 := holder{read: both}
	_ = h2
	return passed
}

var topLevel = func(p *int) int { return *p }

func useTopLevel() int {
	n := 1
	return topLevel(&n)
}

func returnsLiteral() func(*int) int {
	return func(p *int) int { return *p }
}

// An option constructor is optionstyle's: it already says take the value.
type Option func(*config)

func WithName(name *string) Option {
	return func(c *config) { c.name = *name }
}
