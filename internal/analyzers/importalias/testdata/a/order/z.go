package order

import zz "a/dep/go-thing" // want `^"a/dep/go-thing" is imported as zz here and mm in m\.go; use one name \(Google style: import renaming\)$`

var _ = zz.F
