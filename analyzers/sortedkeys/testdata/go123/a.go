package a

import (
	"slices"
	"sort"
)

type ID string

type set map[string]bool

type pt struct{ x, y int }

// Nil seeds: the rewrite returns nil for an empty map, as the loop does.
func nilVar(m map[string]int) []string {
	var keys []string
	for k := range m { // want `^keys of m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func nilConv(m map[int]bool) []int {
	keys := []int(nil)
	for k := range m { // want `^keys of m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}

func nilCollect(m map[string]int) []string {
	var keys []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	return keys
}

func slicesSort(m map[ID]int) []ID {
	var keys []ID
	for k := range m { // want `^keys of m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// Float keys sorted by sort.Float64s are reported as Sorted: slices.Sorted
// orders NaNs first, as sort.Float64s does since Go 1.22. A sort.Slice with <
// is not a strict weak order when NaNs are present, so its result can differ
// from slices.Sorted's: only the Collect message.
func floats(m map[float64]int) ([]float64, []float64) {
	var keys []float64
	for k := range m { // want `^keys of m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Float64s(keys)
	var less []float64
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		less = append(less, k)
	}
	sort.Slice(less, func(i, j int) bool { return less[i] < less[j] })
	return keys, less
}

func values(m map[string]int) ([]int, []int) {
	var vals []int
	for _, v := range m { // want `^values of m are appended and sorted by hand; use slices\.Sorted\(maps\.Values\(m\)\) \(Go 1\.23\)$`
		vals = append(vals, v)
	}
	sort.Ints(vals)
	var more []int
	for _, v := range m { // want `^values of m are collected in a loop; use slices\.Collect\(maps\.Values\(m\)\) \(Go 1\.23\)$`
		more = append(more, v)
	}
	return vals, more
}

// Any key type is collected; a struct key cannot be sorted by slices.Sorted,
// so a custom sort.Slice gets the Collect message.
func structKeys(m map[pt]int) []pt {
	var keys []pt
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].x < keys[j].x })
	return keys
}

// A sort other than the five forms is not slices.Sorted.
func descending(m map[string]int) []string {
	var keys []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] > keys[j] })
	return keys
}

func swappedLess(m map[string]int) []string {
	var keys []string
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[j] < keys[i] })
	return keys
}

// The map may be a field, a named map type or a call, which both forms
// evaluate once.
func operands(s struct{ m map[string]int }, named set, f func() map[string]int) ([]string, []string, []string) {
	var a []string
	for k := range s.m { // want `^keys of s\.m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(s\.m\)\) \(Go 1\.23\)$`
		a = append(a, k)
	}
	sort.Strings(a)
	var b []string
	for k := range named { // want `^keys of named are collected in a loop; use slices\.Collect\(maps\.Keys\(named\)\) \(Go 1\.23\)$`
		b = append(b, k)
	}
	var c []string
	for k := range f() { // want `^keys of f\(\) are collected in a loop; use slices\.Collect\(maps\.Keys\(f\(\)\)\) \(Go 1\.23\)$`
		c = append(c, k)
	}
	return a, b, c
}

// make seeds: the rewrite returns nil, not an empty slice, for an empty map.
func makeCap(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m { // want `^keys of m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(m\)\), which returns nil rather than an empty slice for an empty map \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func makeZero(m map[string]int) []string {
	keys := make([]string, 0)
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\), which returns nil rather than an empty slice for an empty map \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	return keys
}

// Loops in a case clause and in a function literal are found like any other.
func nested(m map[string]int, n int) func() []string {
	switch n {
	case 1:
		var keys []string
		for k := range m { // want `^keys of m are collected in a loop`
			keys = append(keys, k)
		}
		_ = keys
	}
	return func() []string {
		var keys []string
		for k := range m { // want `^keys of m are collected in a loop`
			keys = append(keys, k)
		}
		return keys
	}
}

// Float values with a < comparator get only the Collect message: NaN values
// make the sort.Slice order differ from slices.Sorted's.
func floatValues(m map[string]float64) []float64 {
	var vals []float64
	for _, v := range m { // want `^values of m are collected in a loop; use slices\.Collect\(maps\.Values\(m\)\) \(Go 1\.23\)$`
		vals = append(vals, v)
	}
	sort.Slice(vals, func(i, j int) bool { return vals[i] < vals[j] })
	return vals
}

// A type parameter's type set may hold floats: only the Collect message.
func genericKeys[K interface{ ~int | ~float64 }](m map[K]bool) []K {
	var keys []K
	for k := range m { // want `^keys of m are collected in a loop; use slices\.Collect\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	return keys
}
