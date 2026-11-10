// Package sigchan reports a chan bool whose values are never read: every
// send is a constant, every receive discards its value, and the channel is
// handed on only where it is made, so it only signals, which chan struct{},
// close or a context.Context says plainly (Effective Go: channels;
// go-standards §13; Phase 5 design §7.5).
//
// A field given a local channel, as a constructor stores one it has just
// made, counts as made there; the local is handed on and not reported. A
// local stored in two fields shares its channel between them, so neither
// field is reported.
package sigchan
