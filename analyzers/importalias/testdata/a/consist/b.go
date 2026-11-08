package consist

import (
	gt "a/dep/go-thing" // want `^"a/dep/go-thing" is imported as gt here and th in a\.go( and tt in c_test\.go)?; use one name \(Google style: import renaming\)$`
	rn "a/dep/rename/v2"
)

var (
	_ = gt.F
	_ = rn.F
)
