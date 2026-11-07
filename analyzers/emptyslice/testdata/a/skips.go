package a

import (
	"encoding/json"
	"iter"
	"net"
	"strings"
)

type names []string

type holder struct{ items []string }

var pkg []string

var pkgCmp = pkg == nil

// A named slice type is not an unnamed slice type: its nil may mean something
// (net.IP, json.RawMessage).
func named(ip net.IP, raw json.RawMessage, n names) bool {
	return ip == nil || raw != nil || n == nil
}

// A field is not a parameter or a local.
func field(h holder, p *holder) bool {
	return h.items == nil || p.items != nil
}

// A package-level variable is not a parameter or a local.
func global() bool {
	return pkg == nil || pkg != nil
}

// A local assigned from a call anywhere in the function is not reported.
func fromCall() bool {
	parts := strings.Split("a,b", ",")
	if parts == nil {
		return true
	}
	var later []string
	later = strings.Fields("a b")
	if later != nil {
		return true
	}
	var viaVar = strings.Fields("c")
	return viaVar == nil
}

// One call among several assignments is enough.
func mixed(in []string) bool {
	s := in
	if len(in) > 1 {
		s = strings.Fields("a b")
	}
	return s == nil
}

// A multi-value call assigns every variable on the left.
func multi() bool {
	v, err := parse()
	if err != nil {
		return false
	}
	var a, b = pair()
	c, d := 1, strings.Fields("x")
	_, _ = a, c
	return v == nil || b != nil || d == nil
}

func parse() ([]string, error) { return nil, nil }

func pair() ([]string, []string) { return nil, nil }

// append and make are calls (Ruling): append of nothing stays nil, and the
// call result is the value.
func builtins(in []string) bool {
	a := append(in, "x")
	m := make([]string, 0, 4)
	return a == nil || m != nil
}

// A receive can deliver a nil slice.
func receive(ch chan []string) bool {
	s := <-ch
	return s == nil
}

// A write through a pointer is an assignment from outside the walk: json
// decodes null to nil, and the nil means something.
func decoded(data []byte) bool {
	var s []string
	_ = json.Unmarshal(data, &s)
	return s == nil
}

// A named result is not a parameter or a local (Ruling): return f() assigns
// it without an assignment statement.
func result() (s []string, err error) {
	if s == nil {
		return parse()
	}
	return s, err
}

// A call in a closure assigns the enclosing function's variable.
func closureCall() bool {
	var s []string
	set := func() { s = strings.Fields("a") }
	set()
	return s == nil
}

// Comparisons that are not a slice against nil.
func others(s []string, m map[string]int, p *holder, err error, ch chan int, f func()) bool {
	return len(s) == 0 || m == nil || p != nil || err != nil || ch == nil || f != nil
}

type vector interface{ ~[]float64 }

// A type parameter constrained by a slice type is not a slice type.
func constrained[V vector](v V) bool {
	return v == nil
}

func rowsOf() [][]string { return nil }

func value() any { return nil }

// A range variable over a call result is a call result.
func rangeOverCall() int {
	n := 0
	for _, row := range rowsOf() {
		if row == nil {
			n++
		}
	}
	return n
}

// The same with = instead of :=.
func rangeAssignOverCall() int {
	n := 0
	var row []string
	for _, row = range rowsOf() {
		if row == nil {
			n++
		}
	}
	return n
}

// Ranging over an iterator variable calls it, so its values are call results.
func rangeOverIterator(seq iter.Seq[[]byte]) int {
	n := 0
	for b := range seq {
		if b == nil {
			n++
		}
	}
	return n
}

// Ranging over a channel variable receives from it.
func rangeOverChannel(ch chan []byte) int {
	n := 0
	for b := range ch {
		if b != nil {
			n++
		}
	}
	return n
}

// A type-switch value from a call is a call result, in every clause.
func typeSwitchOverCall() bool {
	switch s := value().(type) {
	case []string:
		return s == nil
	case []int:
		return s != nil
	}
	return false
}
