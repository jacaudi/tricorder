package a

import (
	"errors"
	"fmt"
)

type codeError struct{}

func (codeError) Error() string { return "code" }

// Filler at the start of a wrap (UP-41): every prefix, after leading spaces
// and in any case, with %w or with %v of an error.
func filler(err error, ce codeError, name string) {
	_ = fmt.Errorf("failed to load config: %w", err)       // want `^error wrap starts with "failed to"; say what was being done \("load config: %w"\), since every layer would otherwise repeat "failed to" \(Uber: error wrapping\)$`
	_ = fmt.Errorf("failed reading %s: %w", name, err)     // want `^error wrap starts with "failed";`
	_ = fmt.Errorf("error saving config: %w", err)         // want `^error wrap starts with "error";`
	_ = fmt.Errorf("error: %w", err)                       // want `^error wrap starts with "error:";`
	_ = fmt.Errorf("err: %w", err)                         // want `^error wrap starts with "err:";`
	_ = fmt.Errorf("unable to dial %s: %w", name, err)     // want `^error wrap starts with "unable to";`
	_ = fmt.Errorf("could not open %s: %w", name, err)     // want `^error wrap starts with "could not";`
	_ = fmt.Errorf("  Failed To parse: %w", err)           // want `^error wrap starts with "Failed To";`
	_ = fmt.Errorf("ERROR: %w", err)                       // want `^error wrap starts with "ERROR:";`
	_ = fmt.Errorf("failed to load %s: %v", name, err)     // want `^error wrap starts with "failed to";`
	_ = fmt.Errorf("failed to load %s: %v", name, ce)      // want `^error wrap starts with "failed to";`
	_ = fmt.Errorf("failed to load %[2]s: %[1]v", ce, name) // want `^error wrap starts with "failed to";`
}

// No wrap, no filler, or a format the scanner cannot match to its operands.
func notFiller(err error, name string, args []any) {
	_ = fmt.Errorf("failed to load %s", name)
	_ = fmt.Errorf("failed to load: %v", name)
	_ = errors.New("failed to load config")
	_ = fmt.Errorf("errors in %s: %w", name, err)
	_ = fmt.Errorf("failedto: %w", err)
	_ = fmt.Errorf("load config: %w", err)
	_ = fmt.Errorf("failed to load %s: %w", err)
	_ = fmt.Errorf("failed to load: %w", err, name)
	_ = fmt.Errorf("failed to load %s: %w", args...)
	_ = fmt.Errorf("failed to load %[3]s: %w", name, err)
	_ = fmt.Errorf("failed to load %", err)
}
