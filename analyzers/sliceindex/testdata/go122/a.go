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
