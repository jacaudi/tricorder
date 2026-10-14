package a

import "testing"

func TestCopy(t *testing.T) {
	s := []int{1, 2}
	c := append(s[:0:0], s...) // want `use slices\.Clone\(s\)`
	_ = c
}
