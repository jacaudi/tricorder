package pkgat

import "pkgat/gocmp"

// An import named cmp from another path takes the name.
func other() int {
	return cmp.V // want `^cmp not usable$`
}
