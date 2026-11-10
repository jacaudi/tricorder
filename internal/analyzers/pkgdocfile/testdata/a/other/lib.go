// Package other documents itself in lib.go. // want `^package doc is in lib\.go; move it to doc\.go \(go-standards §11\.2\)$`
package other

// Lib is exported.
func Lib() {}
