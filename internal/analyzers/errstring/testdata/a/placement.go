package a

import (
	"errors"
	"fmt"
	"io"
)

// ErrInvalid marks invalid input.
var ErrInvalid = errors.New("invalid input")

var holder struct{ err error }

// %w before the end of the format (UP-42): one diagnostic per call, however
// many %w come early.
func placement(err, other error, name string) {
	_ = fmt.Errorf("%w: run step", err)               // want `^%w is not at the end of the format; put the cause last \("<context>: %w"\) so the chain reads outer to inner \(Google best practices: placement of %w\)$`
	_ = fmt.Errorf("%w: %w", err, other)              // want `^%w is not at the end of the format`
	_ = fmt.Errorf("%w, %w: two causes", err, other)  // want `^%w is not at the end of the format`
	_ = fmt.Errorf("%[1]w: %[2]s", err, name)         // want `^%w is not at the end of the format`
	_ = fmt.Errorf("%-*d %w: padded", 3, 4, err)      // want `^%w is not at the end of the format`
	_ = fmt.Errorf("100%% of %w: done", err)          // want `^%w is not at the end of the format`
	_ = fmt.Errorf("%w: held", holder.err)            // want `^%w is not at the end of the format`
	_ = fmt.Errorf("%w: made here", errors.New("x"))  // want `^%w is not at the end of the format`
	_ = fmt.Errorf("%w: run step%v", ErrInvalid, err) // ErrInvalid is a sentinel; %v does not place
}

// A sentinel category first, the cause last, trailing spaces, explicit
// indexes, * operands and %%, and formats the scanner skips.
func placed(err, other error, name string) {
	_ = fmt.Errorf("%w: empty name %q", ErrInvalid, name)
	_ = fmt.Errorf("%w: short read", io.EOF)
	_ = fmt.Errorf("%w: %w", ErrInvalid, err)
	_ = fmt.Errorf("run step: %w  ", err)
	_ = fmt.Errorf("run %s: %w", name, err)
	_ = fmt.Errorf("%[2]s: %[1]w", err, name)
	_ = fmt.Errorf("%*d: %w", 3, 4, err)
	_ = fmt.Errorf("%.*f%%: %w", 2, 1.5, err)
	_ = fmt.Errorf("%w", err)
	_ = fmt.Errorf("%v: run step", err)
	_ = fmt.Errorf("%w: run %s", err)
	_ = fmt.Errorf("%[3]w: run", err)
	_ = fmt.Errorf("%[0]w: run", err)
	_ = fmt.Errorf("%[1w: run", err)
	_ = fmt.Errorf("%w: run %", err)
}

// A local named like a sentinel is not one.
func shadow(err error) {
	ErrInvalid := err
	_ = fmt.Errorf("%w: shadowed", ErrInvalid) // want `^%w is not at the end of the format`
}

// One call can break all three clauses, each its own diagnostic.
func all(err error) {
	_ = fmt.Errorf("failed to %w: why?", err) // want `^error string ends with "\?"` `^error wrap starts with "failed to"` `^%w is not at the end of the format`
}
