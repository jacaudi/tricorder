// Package unneeded renames imports that collide with nothing.
package unneeded

import p "a/dep/plain" // want `^import "a/dep/plain" is renamed to p without a collision; drop the alias \(Go code review comments: imports\)$`

var _ = p.F
