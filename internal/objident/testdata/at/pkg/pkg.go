package pkg

// A package-level declaration shadows the builtin in every file of the package.
func clear() {}

func f() {
	return // want `visible: new$`
}
