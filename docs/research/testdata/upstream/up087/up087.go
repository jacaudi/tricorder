// Package up087 shows empty-slice returns and nil emptiness tests.
package up087

// Positive returns nothing for bad input.
func Positive(in []int) []int {
	if len(in) > 10 {
		return []int{} // UP-87: return empty literal instead of nil
	}
	return in
}

// IsEmpty reports whether s has no elements.
func IsEmpty(s []string) bool {
	return s == nil // UP-87: emptiness via nil instead of len(s) == 0
}
