package predeclfree

import n "a/dep/new" // want `^import "a/dep/new" is renamed to n without a collision; drop the alias \(Go code review comments: imports\)$`

// The file does not use the predeclared new, so the name is free.
var _ = n.F
