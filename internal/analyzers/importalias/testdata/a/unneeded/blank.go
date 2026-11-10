package unneeded

import (
	ao "a/dep/alt/other" // want `^import "a/dep/alt/other" is renamed to ao without a collision; drop the alias \(Go code review comments: imports\)$`
	ap "a/dep/alt/plain" // want `^import "a/dep/alt/plain" is renamed to ap without a collision; drop the alias \(Go code review comments: imports\)$`
	_ "a/dep/other"
	. "a/dep/plain"
)

var (
	_ = ao.F
	_ = ap.F
	_ = F
)
