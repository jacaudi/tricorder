// Package gofatal reports a call that stops the test, such as t.Fatal or a
// testify require assertion, made directly in a function literal run by
// sync.WaitGroup.Go, errgroup's Go or TryGo, or time.AfterFunc: it ends only
// that goroutine, not the test (Google best practices: don't call t.Fatal from
// separate goroutines; Phase 5 design §7.2).
package gofatal
