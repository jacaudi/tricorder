package a

import "testing"

func TestReset(t *testing.T) {
	s := []int{1, 2}
	for i := range s { // want `use clear\(s\)`
		s[i] = 0
	}
	m := map[int]int{1: 1}
	for k := range m { // want `use clear\(m\)`
		delete(m, k)
	}
}
