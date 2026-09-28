// Package up085 shows var declarations used for explicit non-zero initialization.
package up085

// Count returns a fixed count.
func Count() int {
	var n = 5 // UP-85: var for explicit non-zero init
	return n
}
