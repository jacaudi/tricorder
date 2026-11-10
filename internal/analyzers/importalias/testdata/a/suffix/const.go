package suffix

import e "errors" // want `^alias e avoids a local name; call it errorspkg \(Google style: import renaming\)$`

// C declares a local constant named like the package.
func C() error {
	const errors = 1
	_ = errors
	return e.New("x")
}
