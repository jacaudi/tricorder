package pkgat

// No cmp is in scope: a suggestion can add the import.
func unbound() int {
	return 0 // want `^cmp usable$`
}

func local() int {
	cmp := 1
	return cmp // want `^cmp not usable$`
}

// A name declared after pos does not shadow the package at pos.
func declaredLater() int {
	if true {
		return 0 // want `^cmp usable$`
	}
	cmp := 2
	return cmp // want `^cmp not usable$`
}

func param(cmp int) int {
	return cmp // want `^cmp not usable$`
}
