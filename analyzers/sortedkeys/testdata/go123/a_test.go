package a

import (
	"sort"
	"testing"
)

func TestKeys(t *testing.T) {
	m := map[string]int{"b": 1, "a": 2}
	var keys []string
	for k := range m { // want `^keys of m are appended and sorted by hand; use slices\.Sorted\(maps\.Keys\(m\)\) \(Go 1\.23\)$`
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) != 2 {
		t.Fatal(keys)
	}
}
