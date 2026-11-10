package a_test

type external struct{}

// External test packages are checked too.
func (e *external) RunExternal() {} // want `^method RunExternal repeats its receiver type external; drop it from the name`

func (e *external) New() {}
