package a

import (
	"fmt"
	"os"
	"strconv"
)

func twoErrors() (error, error) { return nil, nil }

func blankFirst(s string) error {
	_, err := strconv.Atoi(s) // want `err is used only by the next if; declare it in the if statement \(Uber: reduce scope of variables\)`
	if err != nil {
		return err
	}
	return nil
}

func onlyErr(name string) error {
	err := os.Remove(name) // want `err is used only by the next if; declare it in the if statement`
	if err != nil {
		return fmt.Errorf("remove: %w", err)
	}
	return nil
}

// Two new error variables, both unused after the if: both are named.
func twoNew() error {
	e1, e2 := twoErrors() // want `e1, e2 are used only by the next if; declare them in the if statement \(Uber: reduce scope of variables\)`
	if e1 != nil || e2 != nil {
		return e1
	}
	return nil
}

// One of them used only in the if's body: still not used after it.
func usedInBody() error {
	e1, e2 := twoErrors() // want `e1, e2 are used only by the next if; declare them in the if statement`
	if e1 != nil {
		return e2
	}
	return nil
}

// A blank among the names is ignored; the message names err only.
func blankSecond() error {
	err, _ := twoErrors() // want `err is used only by the next if; declare it in the if statement`
	if err != nil {
		return err
	}
	return nil
}

// Uses in an else-if and in the else block are inside the if.
func elseUses(s string) error {
	err := os.Remove(s) // want `err is used only by the next if; declare it in the if statement`
	if err != nil {
		return nil
	} else if s == "" {
		fmt.Println(err)
	} else {
		return err
	}
	return nil
}

// Case clauses, loop bodies and literals each have their own list.
func nested95(names []string, mode int) {
	for _, n := range names {
		err := os.Remove(n) // want `err is used only by the next if; declare it in the if statement`
		if err != nil {
			fmt.Println(err)
		}
	}
	switch mode {
	case 1:
		err := os.Remove("x") // want `err is used only by the next if; declare it in the if statement`
		if err != nil {
			fmt.Println(err)
		}
	}
	_ = func() error {
		err := os.Remove("y") // want `err is used only by the next if; declare it in the if statement`
		if err != nil {
			return err
		}
		return nil
	}
}

// A later statement that does not mention it is no use.
func laterUnrelated(s string) error {
	err := os.Remove(s) // want `err is used only by the next if; declare it in the if statement`
	if err != nil {
		return err
	}
	fmt.Println("done")
	return nil
}

// The same name declared again after the if is another variable.
func redeclaredAfter(s string) error {
	err := os.Remove(s) // want `err is used only by the next if; declare it in the if statement`
	if err != nil {
		return err
	}
	{
		err := os.Remove(s + "2")
		return err
	}
}
