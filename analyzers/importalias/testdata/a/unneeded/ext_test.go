package unneeded_test

import q "a/dep/plain" // want `^import "a/dep/plain" is renamed to q without a collision; drop the alias \(Go code review comments: imports\)$`

var _ = q.F
