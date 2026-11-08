package four

import (
	crand "crypto/rand"
	"math/rand"
)

// E collides with math/rand, which justifies the alias.
var (
	_ = crand.Reader
	_ = rand.Int
)
