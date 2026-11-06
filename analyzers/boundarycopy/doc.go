// Package boundarycopy reports a slice or map crossing an API boundary
// without a copy (Uber: copy slices and maps at boundaries; Phase 5c
// addendum §5.6): a method that locks a mutex of its receiver and returns a
// receiver slice or map field itself, which the caller then reads without
// the lock; and an exported method that stores a slice or map parameter in a
// receiver field, so later changes by the caller alter the receiver.
//
// Constructors, struct literals, unlocked returns (Uber's "be wary" is
// judgement there) and copies are not reported. On go1.21+ files the message
// names slices.Clone or maps.Clone when the package name is free or imported
// at the report.
//
// Known false positive (D153): a setter documented as taking ownership of its
// argument. Suppress it with //nolint:tricorder // boundarycopy: <why>.
package boundarycopy
