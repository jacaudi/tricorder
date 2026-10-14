package a

import "testing"

func TestReverse(t *testing.T) {
	s := []int{1, 2}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 { // want `use slices\.Reverse\(s\)`
		s[i], s[j] = s[j], s[i]
	}
}
