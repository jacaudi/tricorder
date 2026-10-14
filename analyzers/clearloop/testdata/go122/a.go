package a

func rangeInt(s, other []int, arr [3]int) {
	for i := range len(s) { // want `^loop zeroes every element of s one at a time; use clear\(s\) \(Go 1.21\)$`
		s[i] = 0
	}
	for i := range len(other) { // bound of another slice
		s[i] = 0
	}
	for i := range len(arr) { // arrays are not cleared by clear
		arr[i] = 0
	}
	for i := range 10 { // a constant bound
		s[i] = 0
	}
}
