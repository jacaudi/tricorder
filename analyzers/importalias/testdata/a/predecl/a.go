package predecl

import n "a/dep/new"

// The file calls the predeclared new, which an import named new would hide, so
// the alias is needed.
var (
	_ = new(int)
	_ = n.F
)
