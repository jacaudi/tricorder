package a_test

type external struct{}

// External test packages are checked too.
func (e *external) NewExternal() {} // want `^method NewExternal repeats its receiver type external; drop it from the name`

func (e *external) New() {}
