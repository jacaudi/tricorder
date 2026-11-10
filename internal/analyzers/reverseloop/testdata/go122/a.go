package a

// modernize rangeint turns the half-length loop into this spelling.
func halfRange(s []int) {
	for i := range len(s) / 2 { // want `use slices\.Reverse\(s\)`
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func fullRange(s []int) {
	for i := range len(s) { // swaps every pair twice
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func halfOfOther(s, t []int) {
	for i := range len(t) / 2 {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func thirds(s []int) {
	for i := range len(s) / 3 {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func constantBound(s []int) {
	for i := range 2 {
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
}

func assignedIndex(s []int) {
	var i int
	for i = range len(s) / 2 { // i outlives the loop
		s[i], s[len(s)-1-i] = s[len(s)-1-i], s[i]
	}
	_ = i
}

func noIndex(s []int) {
	for range len(s) / 2 {
		s[0], s[len(s)-1] = s[len(s)-1], s[0]
	}
}
