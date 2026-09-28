// Package up097 shows Yoda conditions.
package up097

// Limit is the maximum.
const Limit = 10

// IsZero reports whether x is zero.
func IsZero(x int) bool {
	return 0 == x // UP-97: literal on the left
}

// AtLimit reports whether x is at the limit.
func AtLimit(x int) bool {
	return Limit == x // UP-97: named constant on the left
}
