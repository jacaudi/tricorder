// Package ptrparam reports a parameter of pointer-to-basic type, or of
// pointer to an alias of an interface (*any), that its function reads only
// as *p: no nil comparison, no write or address through it, no use of p
// itself. "If a function refers to its argument x only as *x throughout,
// then the argument shouldn't be a pointer" (Go code review comments: pass
// values; Google style: pass values; Phase 5c addendum §5.10).
//
// Function declarations and function literals bound to a local variable that
// is only called are checked. Signatures fixed elsewhere are skipped: methods
// matching an exported interface of a directly imported package, or any
// interface of this package, functions used as values, unbound function literals, and option
// constructors (optionstyle's). Pointers to maps, channels and non-alias
// interfaces are gocritic's ptrToRefParam.
//
// Known false positive (addendum §5.10): a pointee read repeatedly, in a loop
// or a callback, to see changes made elsewhere. Suppress it with
// //nolint:tricorder // ptrparam: <why>.
package ptrparam
