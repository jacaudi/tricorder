package a_test

type external struct{}

// External test packages are checked too.
func (x *external) Method() {} // want `^receiver x does not abbreviate external; use a one or two letter abbreviation of the type`

func (e *external) Right() {}
