// Package sliceindex reports a loop that returns the index of the first
// matching element of a slice, or -1, which Go 1.21 slices.Index and
// slices.IndexFunc replace (modern-go-guidelines; Phase 4 design §5.2). It
// skips a loop whose condition reads s[i] unordered with a call that is
// neither a builtin nor a conversion: the call may write the backing array
// through another path, which the loop re-reads and the IndexFunc predicate,
// holding a copy taken before the call, does not. A read among the call's
// arguments, or on the left of a && or || whose right operand holds the call,
// is ordered before it and stays reported.
package sliceindex
