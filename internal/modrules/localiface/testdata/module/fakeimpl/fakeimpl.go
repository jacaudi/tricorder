// Package fakeimpl has an interface whose one implementation is a test fake.
package fakeimpl

// Walker is used by visit alone; its only implementation is test-like, so
// singleimpl does not report it and localiface must.
type Walker interface{ Step(node string) }

func visit(w Walker) { w.Step("") }
