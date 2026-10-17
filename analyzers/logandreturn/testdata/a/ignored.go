package a

import (
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
)

// Returns that do not carry the logged error.

func checked(fn func() error) bool {
	err := fn()
	log.Print(err)
	return err != nil
}

func matched(fn func() error) bool {
	err := fn()
	log.Print(err)
	return errors.Is(err, errSentinel)
}

func wrapped(fn func() error, wrap func(error) error) error {
	err := fn()
	log.Print(err)
	return wrap(err) // only a direct operand of fmt.Errorf or errors.Join carries
}

func text(fn func() error) error {
	err := fn()
	log.Print(err)
	return fmt.Errorf("step: %s", err.Error())
}

func other(fn func() error) error {
	err := fn()
	log.Print(err)
	return errSentinel
}

// The error is assigned between the log and the return.

func reassigned(fn, retry func() error) error {
	err := fn()
	log.Print(err)
	err = retry()
	return err
}

func redeclared(fn func() error, count func() (int, error)) (int, error) {
	err := fn()
	log.Print(err)
	n, err := count()
	return n, err
}

func nestedAssign(fn func() error, ok bool) error {
	err := fn()
	log.Print(err)
	if ok {
		err = nil
	}
	return err
}

// A later assignment in the same statement that does not assign the error
// does not undo the one that does.
func siblingAssign(fn func() error, ok bool) error {
	err := fn()
	log.Print(err)
	x := 0
	if ok {
		err = nil
		x = 1
	}
	_ = x
	return err
}

// The log and the return are in different statement lists.
func lists(fn func() error) error {
	err := fn()
	if err != nil {
		log.Print(err)
	}
	return err
}

// Calls that stop the program, or configure or build a logger, are not
// logging calls.

func fatal(fn func() error) error {
	err := fn()
	log.Fatal(err)
	return err
}

func panics(fn func() error) error {
	err := fn()
	log.Panicf("step: %v", err)
	return err
}

func prefix(fn func() error) error {
	err := fn()
	log.SetPrefix(err.Error())
	return err
}

func newLogger(fn func() error) error {
	err := fn()
	log.New(os.Stderr, err.Error(), 0)
	return err
}

func with(fn func() error) error {
	err := fn()
	slog.With("err", err)
	return err
}

// Only calls declared in a logging package count, resolved by object.

type logger interface{ Error(msg string, args ...any) }

func localLogger(l logger, fn func() error) error {
	err := fn()
	l.Error("step failed", "err", err)
	return err
}

func printed(fn func() error) error {
	err := fn()
	fmt.Println(err)
	return err
}

// What is logged is not the error returned.

func notLogged(fn func() error) error {
	err := fn()
	slog.Info("step done", "attempt", 1)
	return err
}

type step struct{ err error }

// Only an identifier carries the error; s.err is a field selection.
func (s *step) field() error {
	log.Print(s.err)
	return s.err
}
