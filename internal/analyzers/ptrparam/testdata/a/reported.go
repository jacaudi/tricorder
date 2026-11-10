package a

import (
	"fmt"
	"io"
	"time"
)

// A pointer to a basic type read only as *p.
func greet(name *string) string { // want `^name is a \*string read only as \*name; take the string value instead, and callers then dereference at the call, so a nil argument panics there \(Go code review comments: pass values\)$`
	return "hello " + *name
}

// Reads through parentheses, and several reads, still only read.
func double(n *int) int { // want `^n is a \*int read only as \*n; take the int value instead,`
	return (*n) + *(n)
}

// byte and rune are basic types; each name in a field list is judged on its
// own.
func same(b *byte, r *rune) bool { // want `^b is a \*byte read only as \*b; take the byte value instead,` `^r is a \*rune read only as \*r; take the rune value instead,`
	return rune(*b) == *r
}

func sum(x, y *float64) float64 { // want `^x is a \*float64 read only as \*x` `^y is a \*float64 read only as \*y`
	return *x + *y
}

// A named type whose underlying type is basic, of this package or another.
type ID string

func lookup(id *ID) string { // want `^id is a \*ID read only as \*id; take the ID value instead,`
	return string(*id)
}

func wait(d *time.Duration) { // want `^d is a \*time.Duration read only as \*d; take the time.Duration value instead,`
	time.Sleep(*d)
}

// A pointer to an alias of an interface, which gocritic's ptrToRefParam
// misses.
func describe(v *any) string { // want `^v is a \*any read only as \*v; take the any value instead,`
	return fmt.Sprint(*v)
}

type reader = io.Reader

func drain(r *reader) ([]byte, error) { // want `^r is a \*reader read only as \*r; take the reader value instead,`
	return io.ReadAll(*r)
}

// The parameter type may be an alias of the pointer type.
type text = *string

func show(s text) string { // want `^s is a \*string read only as \*s; take the string value instead,`
	return *s
}

// Reads in a function literal are reads. Known false positive (addendum
// §5.10): a callback that reads the pointee later to see changes made
// elsewhere.
func later(n *int) func() int { // want `^n is a \*int read only as \*n`
	return func() int { return *n }
}

// Methods whose signature no interface fixes, generic functions, and
// unnamed results.
type counter int

func (c counter) add(n *int) int { // want `^n is a \*int read only as \*n`
	return int(c) + *n
}

func pick[T any](v T, s *string) (T, string) { // want `^s is a \*string read only as \*s`
	return v, *s
}

// A method whose name matches a method of this package's interface, but not
// its signature, is not fixed by it.
type namer interface{ name(p *string) string }

type person struct{}

func (person) name(p *int) string { // want `^p is a \*int read only as \*p`
	return fmt.Sprint(*p)
}

// A function literal bound to a local variable that is only ever called.
func literals() string {
	format := func(p *float64) string { // want `^p is a \*float64 read only as \*p`
		return fmt.Sprint(*p)
	}
	var quote = func(s *string) string { // want `^s is a \*string read only as \*s`
		return "'" + *s + "'"
	}
	var count func(*int) int = func(n *int) int { // want `^n is a \*int read only as \*n`
		return *n
	}
	x, s, n := 1.5, "a", 2
	defer format(&x)
	return format(&x) + (quote)(&s) + fmt.Sprint(count(&n))
}
