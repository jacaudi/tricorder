package pkgat

import c "cmp"

// The standard cmp under another name leaves cmp itself unbound.
func renamed() int {
	return c.Compare(1, 2) // want `^cmp usable$`
}
