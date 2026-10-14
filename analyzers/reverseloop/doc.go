// Package reverseloop reports a loop that reverses a slice one swap at a
// time, which Go 1.21 slices.Reverse does in one call (modern-go-guidelines;
// Phase 4 design §5.4).
package reverseloop
