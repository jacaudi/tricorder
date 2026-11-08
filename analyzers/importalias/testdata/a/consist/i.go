package consist

import (
	ia "a/dep/liar" // want `^"a/dep/liar" is imported as ia here and ib in i\.go; use one name \(Google style: import renaming\)$`
	ib "a/dep/liar" // want `^"a/dep/liar" is imported as ib here and ia in i\.go; use one name \(Google style: import renaming\)$`
)

var (
	_ = ia.F
	_ = ib.F
)
