package a

import "testing"

func TestPrune(t *testing.T) {
	m := map[string]int{"a": -1, "b": 1}
	for k, v := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if v < 0 {
			delete(m, k)
		}
	}
	if len(m) != 1 {
		t.Fatal(m)
	}
}
