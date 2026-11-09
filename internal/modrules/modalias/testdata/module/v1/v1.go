// Package v1 renames lib/vari in a file; its test file renames it differently.
package v1

import p1 "fixture/modalias/lib/vari"

// Name returns the vari library's name.
func Name() string { return p1.Name }
