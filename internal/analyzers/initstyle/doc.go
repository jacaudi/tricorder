// Package initstyle reports declarations that Effective Go and Uber write
// another way (Effective Go: allocation with make, composite literals; Uber:
// local variable declarations, use var for zero-value structs; Phase 5c
// addendum §5.5): new of a slice, map or chan type; new(T) or &T{} filled
// field by field; var x = v inside a function; and x := T{} for a zero
// struct or array.
//
// Grouped var ( … ) blocks, multi-name declarations and typed declarations
// are not reported by the declaration clauses (new of a slice, map or chan
// type is reported wherever it appears). x := T{} is not reported for an empty map literal, and
// empty slice literals, var s = []T{} included, are left to revive
// enforce-slice-style, which asks for a nil slice. Protobuf messages, which
// declare ProtoReflect, are filled field by field as Google best practices
// show.
package initstyle
