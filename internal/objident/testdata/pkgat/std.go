package pkgat

import "cmp"

func std() int {
	return cmp.Compare(1, 2) // want `^cmp usable$`
}
