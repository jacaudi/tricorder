package up031

// Wrapped returns one when the wrapped line
//   is indented by accident, which makes it a code block.
func Wrapped() int { return 1 } // UP-31: accidental code block
