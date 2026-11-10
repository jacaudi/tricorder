package a

import (
	"errors"
	"strings"
)

// One fixed string is not an enum.
func One(s string) bool { return s == "a" }

// The same string twice is one distinct string.
func Same(s string) bool { return s == "a" || s != "a" }

// Comparing with a variable or between parameters is not a fixed string.
func Vars(a, b string) bool { return a == b || a == strings.ToUpper(b) }

// A comparison that is not on the parameter itself is not counted.
func Derived(s string) bool { return strings.ToLower(s) == "a" || strings.ToLower(s) == "b" }

// A prefix test is not a comparison with a constant.
func Prefix(s string) bool { return strings.HasPrefix(s, "a") || strings.HasPrefix(s, "b") }

// An ordering comparison is not an equality.
func Order(s string) bool { return s < "a" || s > "z" }

// An unexported function is not API.
func unexported(s string) bool { return s == "a" || s == "b" }

type server struct{}

// An unexported method is not API.
func (server) handle(s string) bool { return s == "a" || s == "b" }

// A parameter of a named string type is already typed.
func Typed(m Mode) bool { return m == "a" || m == "b" }

// A variadic parameter is a slice.
func Variadic(s ...string) bool { return len(s) > 0 && (s[0] == "a" || s[0] == "b") }

// Parse functions turn a string into the type.
func ParseMode(s string) (Mode, error) {
	switch s {
	case "a":
		return "a", nil
	case "b":
		return "b", nil
	}
	return "", errors.New("bad")
}

func ParseFlag(s string) bool { return s == "a" || s == "b" }

func Unmarshal(s string) bool { return s == "a" || s == "b" }

func UnmarshalText(s string) bool { return s == "a" || s == "b" }

// A method named Set is flag.Value's.
func (m *Mode) Set(s string) error {
	if s == "a" || s == "b" {
		*m = Mode(s)
		return nil
	}
	return errors.New("bad")
}

// A function that returns a named string type is the parser into it.
func Classify(s string) Mode {
	switch s {
	case "a":
		return "a"
	case "b":
		return "b"
	}
	return ""
}

func ClassifyErr(s string) (Mode, error) {
	if s == "a" || s == "b" {
		return Mode(s), nil
	}
	return "", errors.New("bad")
}

// A shadowing parameter of a closure is another object.
func Shadow(s string) func(string) bool {
	_ = s == "a"
	return func(s string) bool { return s == "b" }
}

// A function named Set is not a flag.Value method.
func Set(s string) bool { return s == "a" || s == "b" } // want `parameter s is compared with fixed strings \("a", "b"\)`

// A method that is not named Parse or Set is checked.
func (m *Mode) Reset(s string) bool { return s == "a" || s == "b" } // want `parameter s is compared with fixed strings \("a", "b"\)`

// The empty string is an emptiness test, not an enum value: with one other
// string there is one fixed string.
func Empty(s string) bool { return s == "" || s == "a" }

func EmptySwitch(s string) bool {
	switch s {
	case "":
		return false
	case "?":
		return true
	}
	return false
}
