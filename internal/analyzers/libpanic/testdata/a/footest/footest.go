// Package footest is a test-support package: importable, shipped code that is
// not a _test.go file, so its panics are reported (design D87).
package footest

// Fail stops a fake server.
func Fail() { panic("fake failure") } // want `panic in library code`
