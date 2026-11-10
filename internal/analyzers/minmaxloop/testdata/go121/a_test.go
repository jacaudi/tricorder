package a

import "testing"

func TestMax(t *testing.T) {
	s := []int{1}
	m := s[0] // want `use slices\.Max\(s\)`
	for _, v := range s {
		if v > m {
			m = v
		}
	}
}
