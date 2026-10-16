package decl

// A package-level declaration takes the name in every file of the package.
func cmp() {}

func f() {
	return // want `^cmp not usable$`
}
