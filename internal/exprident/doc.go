// Package exprident judges expressions for the idiom rules that move, merge or
// rewrite them: whether an expression is effect-free and the same as another,
// whether it is a reference that dereferences no pointer, whether it is
// written as a given integer literal, which operand's address it takes, and
// whether it is a part of a variable reached without a pointer; and how to
// print an operand a message indexes.
package exprident
