// Package mustcall reports a Must* call, or a regexp compile of a constant
// pattern, inside a function body other than init, main in package main or
// another Must* function, where its input is checked on every call instead
// of once at startup (Google style: Must functions; go-standards §4.5, §5.4).
//
// It does not check _test.go files: tests are an allowed place.
package mustcall
