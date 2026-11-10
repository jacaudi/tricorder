package a

import (
	"slices"
	"sort"
	"strings"
)

type IDs []ID

// An empty composite literal is a deliberate non-nil seed (D140).
func emptyLit(m map[string]int) []string {
	keys := []string{}
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// Any other capacity or length, a named constant length, or a seed with a
// value.
const zero = 0

func otherSeeds(m, n map[string]int) ([]string, []string, []string, []string, []string, []string) {
	a := make([]string, 0, 10)
	for k := range m {
		a = append(a, k)
	}
	b := make([]string, 0, len(n))
	for k := range m {
		b = append(b, k)
	}
	c := make([]string, zero)
	for k := range m {
		c = append(c, k)
	}
	d := make([]string, 1)
	for k := range m {
		d = append(d, k)
	}
	e := []string{"first"}
	for k := range m {
		e = append(e, k)
	}
	var f = []string(nil)
	for k := range m {
		f = append(f, k)
	}
	return a, b, c, d, e, f
}

func size(m map[string]int) int { return len(m) }

func otherSeeds2(m map[string]int, other []string, line string) ([]string, []string, []string, []string, []string, int) {
	a := []string(other)
	for k := range m {
		a = append(a, k)
	}
	b := make([]string, 0, size(m))
	for k := range m {
		b = append(b, k)
	}
	c := strings.Fields(line)
	for k := range m {
		c = append(c, k)
	}
	var (
		d []string
		n int
	)
	for k := range m {
		d = append(d, k)
	}
	e, n := []string(nil), 1
	for k := range m {
		e = append(e, k)
	}
	return a, b, c, d, e, n
}

// The statement before the loop declares another slice.
func otherSeeded(m map[string]int, keys []string) ([]string, []string) {
	other := []string(nil)
	for k := range m {
		keys = append(keys, k)
	}
	return keys, other
}

// The seed's element type must be the key's, and the slice type unnamed.
func seedTypes(m map[ID]int, s map[string]int) (IDs, []any, []string) {
	var keys IDs
	for k := range m {
		keys = append(keys, k)
	}
	var anys []any
	for k := range s {
		anys = append(anys, k)
	}
	var vals []string
	for _, v := range m {
		vals = append(vals, string(rune(v)))
	}
	return keys, anys, vals
}

// The loop body must be exactly the append of the loop variable.
func bodies(m map[string]int) ([]string, []string, []string, []string) {
	var a []string
	for k := range m {
		if k == "" {
			continue
		}
		a = append(a, k)
	}
	var b []string
	for k, v := range m {
		if v > 0 {
			b = append(b, k)
		}
	}
	var c []string
	for k := range m {
		c = append(c, k, k)
	}
	var d []string
	for k := range m {
		d = append(d, k+"!")
	}
	return a, b, c, d
}

func add(s []string, k string) []string { return append(s, k) }

func bodies2(m map[string]int, other []string) ([]string, []string, []string, int) {
	n := 0
	var a []string
	for k := range m {
		a = append(a, k)
		n++
	}
	var b []string
	for k := range m {
		b = add(b, k)
	}
	var c []string
	for k := range m {
		c = append(other, k)
	}
	return a, b, c, n
}

// Both loop variables, a blank-value key form, the = form, or no :=.
func loops(m map[string]int) ([]string, []string, []string, []int) {
	var a []string
	for k, v := range m {
		_ = v
		a = append(a, k)
	}
	var b []string
	for k, _ := range m {
		b = append(b, k)
	}
	var k string
	var v int
	var c []string
	for k = range m {
		c = append(c, k)
	}
	var d []int
	for _, v = range m {
		d = append(d, v)
	}
	return a, b, c, d
}

// A statement between the seed and the loop, or no seed at all.
func gaps(m map[string]int, keys []string) ([]string, []string) {
	var a []string
	_ = len(m)
	for k := range m {
		a = append(a, k)
	}
	for k := range m {
		keys = append(keys, k)
	}
	return a, keys
}

// Not a map: a slice, a channel, a type parameter.
func notMaps(s []string, c chan string) ([]string, []string) {
	var a []string
	for _, k := range s {
		a = append(a, k)
	}
	var b []string
	for k := range c {
		b = append(b, k)
	}
	return a, b
}

func typeParam[M ~map[string]int](m M) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// The ranged map names the seed, which the rewrite would read before it is
// declared.
func namesSeed(ms map[int]map[string]int) []string {
	var keys []string
	for k := range ms[len(keys)] {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// After the loop, a statement that sorts another slice, sorts in another
// order or compares other elements is not a sort of the keys: the loop is
// still a collect loop.
func notSorts(m map[string]int, other []string) ([]string, []string, []string, []string) {
	var a []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		a = append(a, k)
	}
	sort.Strings(other)
	var b []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		b = append(b, k)
	}
	slices.Reverse(b)
	var c []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		c = append(c, k)
	}
	sort.Slice(c, func(i, j int) bool { return c[i] < c[0] })
	var f []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		f = append(f, k)
	}
	sort.Slice(f, func(i, j int) bool { return f[0] < f[j] })
	var d []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		d = append(d, k)
	}
	sort.Slice(d, func(i, j int) bool { return other[i] < other[j] })
	var e []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		e = append(e, k)
	}
	sort.SliceStable(e, func(i, j int) bool { return e[i] < e[j] })
	return a, b, c, append(append(d, e...), f...)
}
