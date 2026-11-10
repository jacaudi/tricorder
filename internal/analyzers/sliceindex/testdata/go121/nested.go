package a

// Loops inside a case clause and a closure are found like any other.
func nestedIndex(s []string, x string, op int) int {
	switch op {
	case 1:
		for i, v := range s { // want `use slices.Index\(s, x\)`
			if v == x {
				return i
			}
		}
		return -1
	}
	find := func() int {
		for i, v := range s { // want `use slices.Index\(s, x\)`
			if v == x {
				return i
			}
		}
		return -1
	}
	return find()
}
