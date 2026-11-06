// Package ptrstringer reports a value printed by fmt, log, testing or a
// printf wrapper whose String or Error method is declared only on its
// pointer type, so fmt prints the value's fields instead (Effective Go:
// printing; Phase 5c addendum §5.2).
//
// It checks the operands that fmt prints through those methods: every
// operand of a print-kind call, and, for a constant format, those of %s, %q,
// %x, %X and %v without #. It skips types with a Format method, types whose
// underlying type is a map, chan or func (refrecv reports their pointer
// receivers), and calls inside the type's own String, Error or Format
// method, where printing the value without its method avoids recursion.
// Operands nested in slices, maps or structs, and slog attributes, are not
// checked. It checks _test.go files too.
package ptrstringer
