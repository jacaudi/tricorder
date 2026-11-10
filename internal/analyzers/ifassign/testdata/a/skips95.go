package a

import (
	"fmt"
	"os"
	"strconv"
)

type myErr struct{}

func (*myErr) Error() string { return "my" }

func mk() *myErr { return nil }

func mkNamed() (error, error) { return nil, nil }

// A non-error variable: the variable is the point (D209).
func nonError(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func value(s string) int {
	got := len(s)
	if got > 3 {
		return 1
	}
	return 0
}

// A concrete type that implements error is not of type error.
func concrete() error {
	e := mk()
	if e != nil {
		return e
	}
	return nil
}

func multiLine(s string) error {
	err := os.WriteFile(s,
		nil, 0o600)
	if err != nil {
		return err
	}
	return nil
}

func multiLineLiteral(s string) error {
	err := func() error {
		return os.Remove(s)
	}()
	if err != nil {
		return err
	}
	return nil
}

func usedAfter(s string) error {
	err := os.Remove(s)
	if err != nil {
		fmt.Println("failed")
	}
	return err
}

func usedAfterInClosure(s string) func() error {
	err := os.Remove(s)
	if err != nil {
		return nil
	}
	return func() error { return err }
}

func usedAfterDeferred(s string) {
	err := os.Remove(s)
	if err != nil {
		return
	}
	defer func() { fmt.Println(err) }()
}

// One of two variables used after the if is enough.
func oneUsedAfter() error {
	e1, e2 := mkNamed()
	if e1 != nil {
		return nil
	}
	return e2
}

func notAnIf(s string) error {
	err := os.Remove(s)
	fmt.Println("between")
	if err != nil {
		return err
	}
	return nil
}

func nextIsSwitch(s string) error {
	err := os.Remove(s)
	switch {
	case err != nil:
		return err
	}
	return nil
}

func lastStatement(s string) {
	err := os.Remove(s)
	_ = err
}

func ifWithInit(s string) error {
	err := os.Remove(s)
	if ok := s != ""; err != nil && ok {
		return err
	}
	return nil
}

func condWithoutErr(s string, ok bool) error {
	err := os.Remove(s)
	if ok {
		return err
	}
	return nil
}

// Only the first condition counts: the else-if is not the condition of the next if.
func elseIfCond(s string) error {
	err := os.Remove(s)
	if s == "" {
		return nil
	} else if err != nil {
		return err
	}
	return nil
}

// An error redeclared by a multi-name := is reused, not new: folding it
// would change which variable the code means.
func reused() error {
	var err error
	e, err := mkNamed()
	if e != nil || err != nil {
		return e
	}
	return err
}

func reusedUsedAfter() error {
	var err error
	_ = err
	e, err := mkNamed()
	if e != nil {
		return nil
	}
	return nil
}

func assignNotDefine(s string) error {
	var err error
	err = os.Remove(s)
	if err != nil {
		return err
	}
	return nil
}
