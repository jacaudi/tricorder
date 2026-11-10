package consist

import (
	"a/dep/go-other"
	_ "a/dep/go-thing"
	thing "a/dep/go-thing"
)

var (
	_ = other2.F
	_ = thing.F
)
