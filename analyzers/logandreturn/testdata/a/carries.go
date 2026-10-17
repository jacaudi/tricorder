package a

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
)

var errSentinel = errors.New("sentinel")

type opError struct {
	Op  string
	Err error
}

func (e *opError) Error() string { return e.Op + ": " + e.Err.Error() }

type codeError struct {
	code int
	err  error
}

func (e codeError) Error() string { return e.err.Error() }

// Each form of a return that carries the logged error.

func ident(fn func() error) error {
	if err := fn(); err != nil {
		slog.Error("step failed", "err", err) // want `^err is logged here and returned on line 32; handle an error once: return it with context and let the caller log it, or log it and stop returning it \(Uber: handle errors once\)$`
		return err
	}
	return nil
}

func errorf(ctx context.Context, logger *slog.Logger, fn func() error) error {
	if err := fn(); err != nil {
		logger.ErrorContext(ctx, "step failed", "error", err) // want `err is logged here and returned on line 40;`
		return fmt.Errorf("step: %w", err)
	}
	return nil
}

func join(fn func() error) error {
	if err := fn(); err != nil {
		log.Printf("step: %v", err) // want `err is logged here and returned on line 48;`
		return errors.Join(err, errSentinel)
	}
	return nil
}

func keyedLiteral(fn func() error) error {
	if err := fn(); err != nil {
		log.Println(err) // want `err is logged here and returned on line 56;`
		return &opError{Op: "read", Err: err}
	}
	return nil
}

func unkeyedLiteral(fn func() error) error {
	if err := fn(); err != nil {
		log.Print(err) // want `err is logged here and returned on line 64;`
		return codeError{1, err}
	}
	return nil
}

func secondResult(fn func() error) (int, error) {
	if err := fn(); err != nil {
		log.Print(err) // want `err is logged here and returned on line 72;`
		return 0, err
	}
	return 1, nil
}

// The return need not follow the log at once, and Error() mentions err.
func later(l *log.Logger, fn func() error, cleanup func()) error {
	err := fn()
	if err != nil {
		l.Printf("step: %s", err.Error()) // want `err is logged here and returned on line 83;`
		cleanup()
		return err
	}
	return nil
}

// A concrete error type implements error too.
func concrete(op string) error {
	pe := &opError{Op: op, Err: errSentinel}
	slog.Warn("op failed", "err", pe) // want `pe is logged here and returned on line 92;`
	return pe
}

// A function literal's body is its own statement list.
func literal(fn func() error) func() error {
	return func() error {
		err := fn()
		slog.Debug("ran", "err", err) // want `err is logged here and returned on line 100;`
		return err
	}
}

// A case clause is a statement list.
func clause(kind int, fn func() error) error {
	err := fn()
	switch kind {
	case 1:
		log.Print(err) // want `err is logged here and returned on line 110;`
		return err
	}
	return nil
}

// Of two logged errors, the one returned is named.
func second(first error, fn func() error) error {
	err := fn()
	slog.Error("both", "first", first, "err", err) // want `err is logged here and returned on line 119;`
	return err
}
