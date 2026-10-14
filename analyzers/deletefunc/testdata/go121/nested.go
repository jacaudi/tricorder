package a

// Loops inside a closure and a case clause are found like any other.
func nestedDelete(m map[string]int, op int) func() {
	switch op {
	case 1:
		for k, v := range m { // want `use maps.DeleteFunc\(m, <predicate>\)`
			if v < 0 {
				delete(m, k)
			}
		}
	}
	return func() {
		for k := range m { // want `use maps.DeleteFunc\(m, <predicate>\)`
			if k == "" {
				delete(m, k)
			}
		}
	}
}
