// Package typealias reports a type alias that is not a migration aid: an
// alias, generic or not, of a predeclared type, of an unnamed type literal
// other than a pointer, or of a type declared in this package, unless its
// doc comment says Deprecated: (Google style: type aliases; go-standards
// §4.1; Phase 5c addendum §5.9).
//
// Aliases of other packages' types, the migration and re-export shape, are
// not reported, and neither are pointer literals: a defined pointer type has
// no methods, so it would lose the pointee's.
//
// Known false positive (addendum §5.9): a literal aliased so that values of a
// []struct{…}-typed parameter can be written with the short name. Suppress it
// with //nolint:tricorder // typealias: <why>.
package typealias
