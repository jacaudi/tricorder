package a

import "strings"

// Mode is a named string type.
type Mode string

// Alias is the predeclared string under another name.
type Alias = string

const (
	envDev  = "dev"
	envProd = "prod"
)

func Deploy(env string) error { // want `parameter env is compared with fixed strings \("dev", "prod"\); declare a named string type with constants for them \(go-standards §4\.1\)`
	switch env {
	case "dev":
		return nil
	case "prod":
		return errBad
	}
	return nil
}

var errBad error

// A switch case list counts every listed value.
func CaseList(kind string) bool { // want `parameter kind is compared with fixed strings \("a", "b"\)`
	switch kind {
	case "a", "b":
		return true
	}
	return false
}

// Equality and inequality both count, in either operand order.
func Compare(s string) bool { // want `parameter s is compared with fixed strings \("x", "y"\)`
	return s == "x" || "y" != s
}

// Named constants count by value.
func Named(env string) bool { // want `parameter env is compared with fixed strings \("dev", "prod"\)`
	return env == envDev || env == envProd
}

// A comparison in a tagless switch and in a closure counts.
func Tagless(s string) func() bool { // want `parameter s is compared with fixed strings \("p", "q"\)`
	switch {
	case s == "p":
		return nil
	}
	return func() bool { return s == "q" }
}

// The list shows three values sorted, then an ellipsis.
func Many(s string) bool { // want `parameter s is compared with fixed strings \("a", "b", "c", …\)`
	return s == "d" || s == "c" || s == "b" || s == "a"
}

// Each string parameter counts on its own.
func Two(a, b string) bool { // want `parameter a is compared with fixed strings \("1", "2"\)` `parameter b is compared with fixed strings \("3", "4"\)`
	return (a == "1" || a == "2") && (b == "3" || b == "4")
}

// An alias of string is the predeclared string.
func Aliased(s Alias) bool { // want `parameter s is compared with fixed strings \("a", "b"\)`
	return s == "a" || s == "b"
}

// A method reports like a function.
type Client struct{}

func (c *Client) Do(verb string) bool { // want `parameter verb is compared with fixed strings \("get", "put"\)`
	return verb == "get" || verb == "put"
}

// A function that returns a plain string is not a parser into a named type.
func Plain(s string) string { // want `parameter s is compared with fixed strings \("a", "b"\)`
	if s == "a" || s == "b" {
		return "yes"
	}
	return ""
}

func Lower(s string) bool { // want `parameter s is compared with fixed strings \("a", "b"\)`
	_ = strings.ToLower(s)
	return s == "a" || s == "b"
}

// The empty string is not listed or counted: two others remain.
func WithEmpty(s string) bool { // want `parameter s is compared with fixed strings \("a", "b"\)`
	return s == "" || s == "a" || s == "b"
}
