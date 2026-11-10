package consist

import ot "a/dep/go-other" // want `^"a/dep/go-other" is imported as ot here and ox in f\.go; use one name \(Google style: import renaming\)$`

var _ = ot.F
