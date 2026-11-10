// Package constbytes reports a []byte conversion of a constant string, in a
// for or range body, whose result escapes, so it allocates a new slice on
// every iteration (Uber: avoid repeated string-to-byte conversions; Phase 5c
// addendum §5.3).
//
// The compiler moves an escaping conversion to the heap and shares the
// string's bytes for one that does not escape and is not modified, so only
// the shapes that escape in the syntax are reported: an argument of a call
// through an interface method or a func-typed variable, field or parameter; a
// store to a package-level variable, a variable declared before the loop body,
// a map or slice element, or a field, except a field of a struct or array
// declared in the loop body and reached without a dereference, which stays on
// the stack; an element of append; a channel send. A conversion in a return
// runs once per call, and a function literal's body is checked only against
// loops inside the literal.
//
// Known false positives (D153), each suppressed with
// //nolint:tricorder // constbytes: <why>:
//   - an interface call the compiler devirtualizes;
//   - a func variable bound to a concrete closure (diyddns hub_test.go:105).
//
// A concrete callee that stores or boxes its argument, such as fmt.Println,
// is a known miss.
package constbytes
