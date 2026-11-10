package unneeded

import (
	crand "crypto/rand"
	"math/rand"
)

var (
	_ = crand.Reader
	_ = rand.Int
)
