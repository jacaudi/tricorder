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
// A labeled Lock is checked too, and a select, or a labeled if/else chain or
// switch, whose every clause unlocks releases the lock. A re-Lock that restores a lock taken outside its list
// (unlock before blocking, then Lock again) is not checked on its own: the
// outer lock owns the exits after it.
//
// A labeled unlock counts, and a goto to a label later in the checked
// statements is not an exit when the statements from that label release the
// lock; nor is a goto back to a label after the Lock (a goto loop), whose
// statements the check already scans. An unlock or deferred unlock in a bare block { … } counts: the block
// always runs, and a defer runs at function return. One in an if, for or
// switch body runs on some paths only, so it does not.
//
// A short straight-line section, Lock … Unlock with no exit between, is not
// reported (D180).
//
// Known false positive (design §7.1): a lock handed to another function to
// release, such as a delegating func (w *wrap) Lock() { w.mu.Lock() } or a
// helper that returns the locked value. Suppress it with
// //nolint:tricorder // lockdefer: <why>.
package lockdefer
