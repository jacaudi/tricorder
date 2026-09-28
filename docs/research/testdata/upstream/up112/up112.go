// Package up112 grows containers without capacity hints.
package up112

// Double returns each value doubled.
func Double(in []int) []int {
	var out []int // UP-112: var slice appended in a range loop
	for _, v := range in {
		out = append(out, v*2)
	}
	return out
}

// Incr returns each value plus one.
func Incr(in []int) []int {
	out := make([]int, 0) // UP-112: make slice without capacity
	for _, v := range in {
		out = append(out, v+1)
	}
	return out
}

// Index maps each string to its position.
func Index(in []string) map[string]int {
	m := make(map[string]int) // UP-112: make map without size hint
	for i, s := range in {
		m[s] = i
	}
	return m
}
