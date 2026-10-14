package a

import "testing"

func TestIndex(t *testing.T) {
	s := []string{"a"}
	idx := func() int {
		for i, v := range s { // want `use slices\.Index\(s, "a"\)`
			if v == "a" {
				return i
			}
		}
		return -1
	}()
	_ = idx
}
