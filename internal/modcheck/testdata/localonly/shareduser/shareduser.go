// Package shareduser references the interface of shared.
package shareduser

import "fixture/localonly/shared"

func visit(w shared.Walker) { w.WalkShared() }
