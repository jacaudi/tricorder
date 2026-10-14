package a

func belowGate(s []int, m map[string]int) {
	for i := range s {
		s[i] = 0
	}
	for k := range m {
		delete(m, k)
	}
}
