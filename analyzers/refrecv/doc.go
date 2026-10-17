// Package refrecv reports a pointer receiver on a map, channel or function
// type that no method reassigns: the value already refers to shared data, so
// a value receiver does the same (Go code review comments: receiver type;
// Phase 5 design §7.6).
//
// A method that passes its pointer receiver on, as an argument, a
// conversion, an assignment, a return or &r, counts as reassigning it: the
// code it reaches may assign through it, as json.Unmarshal does for a
// decoder, and a value receiver would drop that data.
package refrecv
