// Package refrecv reports a pointer receiver on a map, channel or function
// type that no method reassigns: the value already refers to shared data, so
// a value receiver does the same (Go code review comments: receiver type;
// Phase 5 design §7.6).
package refrecv
