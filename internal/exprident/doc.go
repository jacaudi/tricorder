// Package exprident judges expressions for the idiom rules that move, merge or
// rewrite them: whether an expression is effect-free and the same as another,
// whether it is a reference that dereferences no pointer, whether it is
// written as a given integer literal, which operand's address it takes,
// whether it is a part of a variable reached without a pointer, whether it
// runs no call, and whether it has a type of its own; and how to print an
// operand a message indexes, or any expression a message quotes.
package exprident
