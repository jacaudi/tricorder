// Package consist renames one import path to several aliases.
package consist

import (
	th "a/dep/go-thing" // want `^"a/dep/go-thing" is imported as th here and gt in b\.go( and tt in c_test\.go)?; use one name \(Google style: import renaming\)$`
	rn "a/dep/rename/v2"
)

var (
	_ = th.F
	_ = rn.F
)
