package a

func rangeInt(s []string, x string) int {
	for i := range len(s) { // want `use slices\.Index\(s, x\)`
		if s[i] == x {
			return i
		}
	}
	return -1
}

func rangeIntPredicate(s []string, x string) int {
	for i := range len(s) { // want `use slices\.IndexFunc\(s, <predicate>\)`
		if len(s[i]) > len(x) {
			return i
		}
	}
	return -1
}

func rangeConstant(s []string, x string) int {
	for i := range 3 {
		if s[i] == x {
			return i
		}
	}
	return -1
}

// An array is not a slice: slices.Index does not take it.
func rangeLenArray(arr [3]string, x string) int {
	for i := range len(arr) {
		if arr[i] == x {
			return i
		}
	}
	return -1
}
