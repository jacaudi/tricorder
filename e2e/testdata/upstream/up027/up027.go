// Package up027 shows doc comments with a wrong first word, a fragment, and no final period.
package up027

// Returns one.
func WrongName() int { return 1 } // UP-27: does not begin with the symbol name

// Fragment the thing
func Fragment() int { return 2 } // UP-27: not a full sentence (and no period)

// NoPeriod returns three
func NoPeriod() int { return 3 } // UP-27: no final period

// A Article returns four.
func Article() int { return 4 } // UP-27: leading article (C15: go-standards wants the name first)
