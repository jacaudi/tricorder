package consist

import ox "a/dep/go-other" // want `^"a/dep/go-other" is imported as ox here and ot in d\.go, e\.go; use one name \(Google style: import renaming\)$`

var _ = ox.F
