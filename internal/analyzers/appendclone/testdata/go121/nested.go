package a

// Calls inside a closure and a case clause are found like any other.
func nestedClone(s []int, op int) (func() []int, []int) {
	switch op {
	case 1:
		return nil, append(s[:0:0], s...) // want `use slices.Clone\(s\)`
	}
	return func() []int {
		return append([]int(nil), s...) // want `use slices.Clone\(s\)`
	}, nil
}
