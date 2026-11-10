package consist

import tt "a/dep/go-thing" // want `^"a/dep/go-thing" is imported as tt here and gt in b\.go and th in a\.go; use one name \(Google style: import renaming\)$`

var _ = tt.F
