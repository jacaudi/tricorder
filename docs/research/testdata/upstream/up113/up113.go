// Package up113 draws key material from math/rand.
package up113

import (
	"math/rand"
	randv2 "math/rand/v2"
)

// Key returns a key from math/rand.
func Key() uint64 {
	return rand.Uint64() // UP-113: math/rand for a key
}

// Token returns a token from math/rand/v2.
func Token() uint64 {
	return randv2.Uint64() // UP-113: math/rand/v2 for a key
}
