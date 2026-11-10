package unneeded

import (
	gt "a/dep/go-thing"
	m "a/dep/mod/v2" // want `^import "a/dep/mod/v2" is renamed to m without a collision; drop the alias \(Go code review comments: imports\)$`
	rn "a/dep/rename/v2"
	y "a/dep/yaml.v3" // want `^import "a/dep/yaml.v3" is renamed to y without a collision; drop the alias \(Go code review comments: imports\)$`
)

var (
	_ = gt.F
	_ = rn.F
	_ = y.F
	_ = m.F
)
