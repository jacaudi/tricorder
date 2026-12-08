// Package lockdefer reports a sync lock still held at a return, panic, goto
// or a break or continue that leaves its statement list, or past the end of
// that list, where a deferred unlock would release it (Uber: defer to clean
// up; Effective Go: defer; Phase 5 design §7.1).
//
// runtime.Goexit and a call that stops a test (t.Fatal, t.FailNow, testify's
// require) are exits too: Goexit runs only the deferred calls, so a lock
// held there stays held and the next Lock blocks. os.Exit and log.Fatal are
// not: they run no deferred call, so a defer would not help.
//
// A labeled Lock is checked too. The check follows every path of the
// function's control-flow graph (golang.org/x/tools/go/cfg) through the
// statements after the Lock: an unlock releases the lock on its path, and a
// deferred unlock covers the exits after it, but in a for, range or goto
// loop it runs only at function return, so a path back to the Lock holds
// the lock. A re-Lock that restores a lock taken outside its list (unlock
// before blocking, then Lock again) is not checked on its own: the outer
// lock owns the exits after it.
//
// A short straight-line section, Lock … Unlock with no exit between, is not
// reported (D180).
//
// Known false positive (design §7.1): a lock handed to another function to
// release, such as a delegating func (w *wrap) Lock() { w.mu.Lock() }, a
// helper that returns the locked value, or a goroutine that unlocks it while
// this path parks (go func() { mu.Unlock() }(); select {}). Suppress it with
// //nolint:tricorder // lockdefer: <why>.
package lockdefer
