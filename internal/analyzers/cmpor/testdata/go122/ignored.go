package a

import (
	"cmp"
	"io"
	"os"
	"strings"
	"time"
)

type Mode int

const ModeUnset Mode = 0

var pkgName string

// Only x == <zero>, with the zero written as a literal, is a guard.
func guards(name string, n int, ok bool, m Mode, d time.Duration, other string) {
	if n <= 0 {
		n = 8
	}
	if len(name) == 0 {
		name = defaultName
	}
	if !ok {
		ok = true
	}
	if name != "" {
		name = defaultName
	}
	if 0 == n {
		n = 8
	}
	if name == other {
		name = "b"
	}
	if n == 1 {
		n = 8
	}
	if name == "x" {
		name = "y"
	}
	if m == ModeUnset {
		m = 1
	}
	if d == time.Duration(0) {
		d = time.Second
	}
	if n == -0 {
		n = 8
	}
	_, _, _, _, _ = name, n, ok, m, d
}

// The if must be exactly one assignment of x, with no init and no else.
func shapes(name string, n int, get func() string) {
	if name == "" {
		name = "a"
	} else {
		name += "!"
	}
	if x := get(); name == "" {
		name = x
	}
	if name == "" {
		name = "a"
		n++
	}
	if name == "" {
		name += "a"
	}
	if name == "" {
		name, n = "a", 1
	}
	if name == "" {
		other := "a"
		_ = other
	}
	var other string
	if name == "" {
		other = "a"
	}
	_, _, _ = name, n, other
}

// A fallback with a call, an index, a conversion, a dereference, an
// allocation, x itself, or a field reached through a pointer.
func fallbacks(name string, o *Opts, v Val, get func() string, m map[string]string, p *string, n int) {
	if name == "" {
		name = get()
	}
	if name == "" {
		name = m["k"]
	}
	if name == "" {
		name = string(rune(n))
	}
	if name == "" {
		name = *p
	}
	if v.Name == "" {
		v.Name = o.Dflt.Name
	}
	if v.Port == 0 {
		v.Port = v.Opts.Inner.Port
	}
	if name == "" {
		name = name
	}
	if name == "" {
		name = strings.ToLower("X")
	}
	if p == nil {
		p = new(string)
	}
	_, _, _ = name, v, p
}

// x and the fallback must have identical types.
func mismatched(w io.Writer, a any, b any) {
	if w == nil {
		w = os.Stdout
	}
	if a == nil {
		a = 7
	}
	_, _ = w, a
}

// An interface compared with 0, false or "" is not compared with its zero
// value, nil: cmp.Or would keep an a that holds 0.
func ifaceZero(a, b any) any {
	if a == 0 {
		a = b
	}
	if a == false {
		a = b
	}
	if a == "" {
		a = b
	}
	return a
}

// x must be comparable, not error, and not a type parameter.
func kinds(ps []string, other []string, fn func(), m map[string]int, firstErr, err2 error) {
	if ps == nil {
		ps = other
	}
	if fn == nil {
		fn = func() {}
	}
	if m == nil {
		m = map[string]int{}
	}
	if firstErr == nil {
		firstErr = err2
	}
	_, _, _, _ = ps, fn, m, firstErr
}

func generic[T ~int](v, d T) T {
	if v == 0 {
		v = d
	}
	return v
}

// x must be a local reached without a pointer: a package-level variable, a
// qualified one, a field through a pointer (explicit or embedded), an index
// or a call is skipped.
func shared(o *Opts, v Val, ps []string, m map[string]string, get func() *Opts) {
	if pkgName == "" {
		pkgName = "p"
	}
	if os.Args == nil {
		os.Args = []string{}
	}
	if o.Timeout == 0 {
		o.Timeout = time.Second
	}
	if o.Inner.Port == 0 {
		o.Inner.Port = 80
	}
	if v.Timeout == 0 {
		v.Timeout = time.Second
	}
	if ps[0] == "" {
		ps[0] = "x"
	}
	if m["a"] == "" {
		m["a"] = "x"
	}
	if get().Name == "" {
		get().Name = "x"
	}
}

// cmp.Or writes x even when it is set. A local captured by a function literal
// or whose address is taken can be read elsewhere at the same time, so the
// extra write could race.
func escaping(name string, n int, v Val, port int) {
	done := make(chan bool)
	go func() {
		_ = name
		done <- true
	}()
	if name == "" {
		name = "a"
	}
	<-done
	p := &n
	if n == 0 {
		n = 1
	}
	pp := &v.Inner
	if v.Inner.Port == 0 {
		v.Inner.Port = 1
	}
	func() {
		if port == 0 {
			port = 1
		}
	}()
	_, _ = p, pp
}

// A pointer-receiver method call takes the address of its operand.
type counter struct{ n int }

func (c *counter) bump() { c.n++ }

func implicitAddr() counter {
	var c counter
	c.bump()
	if c.n == 0 {
		c.n = 1
	}
	return c
}

// A float x whose last fallback is a variable is skipped: when every value is
// zero, the if leaves x as that fallback, which may be -0.0, while cmp.Or
// returns +0.0.
func floatVar(f, g float64) float64 {
	if f == 0 {
		f = g
	}
	return f
}

// cmp.Compare chains have a call in every fallback.
func compare(a, b, c, d int) int {
	r := cmp.Compare(a, b)
	if r == 0 {
		r = cmp.Compare(c, d)
	}
	return r
}

// d is captured by a function literal: cmp.Or reads it even when x is set,
// while other code may be writing it.
func escapedFallback(name string) string {
	dflt := "d"
	set := func() { dflt = "y" }
	set()
	if name == "" {
		name = dflt
	}
	return name
}

// A method value with a pointer receiver takes c's address implicitly.
func methodValue() int {
	var c counter
	f := c.bump
	f()
	if c.n == 0 {
		c.n = 1
	}
	return c.n
}

type celsius float64

// A named float type needs a constant fallback: -0.0 (R8).
func namedFloat(t, d celsius) celsius {
	if t == 0 {
		t = d
	}
	return t
}

// A named result is written by every return, so a literal reading it may
// race with the return.
func namedResult(in string) (dflt string) {
	go func() {
		name := in
		if name == "" {
			name = dflt
		}
		_ = name
	}()
	return "x"
}
