package a

// Loops inside a closure and a case clause are found like any other.
func nestedClear(m map[string]int, s []int, op int) func() {
	switch op {
	case 1:
		for k := range m { // want `use clear\(m\)`
			delete(m, k)
		}
	}
	return func() {
		for i := range s { // want `use clear\(s\)`
			s[i] = 0
		}
	}
}
