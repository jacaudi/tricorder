// Package blankvar reports two uses of the blank identifier: an interface
// assertion var _ I = v whose v builds a value where the zero value of its
// type would do (Uber: verify interface compliance), and a placeholder that
// silences the compiler, var _ = x, var _ T or _ = x (Effective Go: the blank
// identifier; Phase 5c addendum §5.4).
//
// An assertion is reported, at any level, when v is &T{…}, a non-empty
// composite literal, or a call that is not a conversion and returns a value
// that is not an interface, new(T) included; nil, conversions and T{} are
// zero-value forms. A placeholder is a package-level var _ = x of an
// identifier or selector, a package-level var _ T with no value, or, in a
// function, _ = x of a local variable. Not placeholders: var _ = f(), which
// runs f; var _ T of an array type, which can assert a constant relation in
// its length; _ = x[i], a bounds-check hint; and _ = p of a parameter, result
// or receiver, which marks it unused on purpose.
package blankvar
