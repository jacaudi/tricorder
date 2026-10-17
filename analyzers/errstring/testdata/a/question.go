package a

import (
	"errors"
	"fmt"
)

const why = "why did it fail?"

// Trailing ? (UP-34), in errors.New and fmt.Errorf, whether or not the
// format parses.
func question(n int, msg string) {
	_ = errors.New("what went wrong?")    // want `^error string ends with "\?"; error strings end without punctuation, since they are wrapped into longer messages \(Go code review comments: error strings\)$`
	_ = fmt.Errorf("bad value %d?", n)    // want `^error string ends with "\?"`
	_ = errors.New(why)                   // want `^error string ends with "\?"`
	_ = fmt.Errorf("bad values %d %d?", n) // want `^error string ends with "\?"`
	_ = errors.New(msg + "?")
	_ = fmt.Errorf(msg)
}

// Endings that revive's error-strings and ST1005 own, closing brackets and
// quotes, and a ? that does not end the string.
func endings() {
	_ = errors.New("ends with a period.")
	_ = errors.New("ends with a colon:")
	_ = errors.New("ends with a bang!")
	_ = errors.New("ends with a newline\n")
	_ = errors.New("ends with a paren (why?)")
	_ = errors.New(`ends with a quote "why?"`)
	_ = errors.New("asks? then goes on")
	_ = errors.New("ends with a space? ")
}
