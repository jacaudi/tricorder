package a

// Loops inside a closure and a case clause are found like any other.
func nestedReverse(s []int, op int) func() {
	switch op {
	case 1:
		for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 { // want `use slices.Reverse\(s\)`
			s[i], s[j] = s[j], s[i]
		}
	}
	return func() {
		for i := 0; i < len(s)/2; i++ { // want `use slices.Reverse\(s\)`
			s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
		}
	}
}
