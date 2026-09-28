// Package up004 shows ALL_CAPS and k-prefixed constants.
package up004

// MAX_SIZE is the maximum size.
const MAX_SIZE = 10 // UP-4: ALL_CAPS

const kMaxSize = 20 // UP-4: k prefix

// Limit returns the limit.
func Limit() int { return MAX_SIZE + kMaxSize }
