// Package oncefunc reports a package-level or local sync.Once that only
// guards one parameterless function, which Go 1.21 sync.OnceFunc, OnceValue
// and OnceValues replace (modern-go-guidelines; Phase 4 design §6.2).
//
// It does not check _test.go files, nor a Do literal that can stop a test:
// the Once functions turn runtime.Goexit, which t.Fatal and t.Skip call,
// into a panic.
package oncefunc
