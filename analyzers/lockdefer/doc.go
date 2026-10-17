// Package lockdefer reports a sync lock still held at a return, panic, goto
// or a break or continue that leaves its statement list, or past the end of
// that list, where a deferred unlock would release it (Uber: defer to clean
// up; Effective Go: defer; Phase 5 design §7.1).
//
// A short straight-line section, Lock … Unlock with no exit between, is not
// reported (D180).
package lockdefer
