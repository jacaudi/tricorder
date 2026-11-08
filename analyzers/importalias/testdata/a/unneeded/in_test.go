package unneeded

import ip "a/dep/other" // want `^import "a/dep/other" is renamed to ip without a collision; drop the alias \(Go code review comments: imports\)$`

var _ = ip.F
