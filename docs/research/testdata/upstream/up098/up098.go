// Package up098 shows line-broken if conditions, signatures and case lines.
package up098

// Sum adds values.
func Sum(a int,
	b int) int { // UP-98: line-broken function signature
	return a + b
}

// Both reports whether both are positive.
func Both(a, b int) bool {
	if a > 0 &&
		b > 0 { // UP-98: line-broken if condition
		return true
	}
	return false
}

// Kind classifies n.
func Kind(n int) string {
	switch n {
	case 1,
		2: // UP-98: line-broken case
		return "small"
	default:
		return "other"
	}
}
