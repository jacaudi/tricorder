package four

import crand "crypto/rand"

// F has no collision; e.go justifies the alias.
var _ = crand.Reader
