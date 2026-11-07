// Package ifassign reports an if/else that assigns one variable in both
// branches (UP-94) and an error variable declared one statement before the
// only if that uses it (UP-95) (Phase 5dg addendum §5.7, D209, D220; Uber:
// unnecessary else, reduce scope of variables). Test files are checked too.
package ifassign
