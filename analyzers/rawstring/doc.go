// Package rawstring reports a string literal whose only escapes are \" and \\
// and a constant built by joining \n-terminated literals with + (Uber: use raw
// string literals to avoid escaping; Google best practices: constant strings;
// Phase 5dg addendum §5.8). It leaves a literal whose escaped quote touches a
// % verb to printfstyle, which advises %q there.
package rawstring
