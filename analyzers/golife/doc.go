// Package golife reports a go statement whose goroutine has no way to stop
// or be waited for: neither the goroutine's body nor its call's arguments
// mention a context, a channel, a select, a WaitGroup, an errgroup or a Cond
// (go-standards §13; Go code review comments: goroutine lifetimes; Phase 5
// design §7.3). Goroutines started directly in a library constructor are left
// to nogoinctor.
package golife
