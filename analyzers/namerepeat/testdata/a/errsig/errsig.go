package errsig

// Error has a method named Error that is not the error interface's.
type Error struct{}

func (e *Error) Error() int { return 0 } // want `^method Error repeats its receiver type Error; drop it from the name`
