// Package r1 renames lib/lnrem inside a line directive region, and again in r1b.go.
package r1

import (
//line ../a/lnrem.go:10:1
	k1 "fixture/modalias/lib/lnrem"
)

// Name returns the lnrem library's name.
func Name() string { return k1.Name }
