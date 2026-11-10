package a

import (
	"errors"
	"fmt"
	"strings"
)

var errNotFound = errors.New("not found")

// An Error() call as an operand of == or !=, on either side.
func isNotFound(err error) bool {
	return err.Error() == "not found" // want `^error compared by its text; compare with errors\.Is or errors\.As against a sentinel or error type, which survives rewording \(Google style: error structure\)\. If the text is the contract under test, suppress with a reason$`
}

func notTimeout(err error) bool {
	return "timeout" != err.Error() // want `^error compared by its text;`
}

// Both operands are Error() calls: each is reported.
func sameText(a, b error) bool {
	return a.Error() == b.Error() // want `^error compared by its text;` `^error compared by its text;`
}

// An Error() call as a switch tag.
func classify(err error) int {
	switch err.Error() { // want `^error compared by its text;`
	case "not found":
		return 404
	}
	return 500
}

// An Error() call as the first argument of each strings matcher.
func matchers(err error) []bool {
	return []bool{
		strings.Contains(err.Error(), "x"),     // want `^error compared by its text;`
		strings.ContainsAny(err.Error(), "xy"), // want `^error compared by its text;`
		strings.HasPrefix(err.Error(), "x"),    // want `^error compared by its text;`
		strings.HasSuffix(err.Error(), "x"),    // want `^error compared by its text;`
		strings.EqualFold(err.Error(), "x"),    // want `^error compared by its text;`
		strings.Index(err.Error(), "x") >= 0,   // want `^error compared by its text;`
		strings.Compare(err.Error(), "x") == 0, // want `^error compared by its text;`
	}
}

// EqualFold and Compare are symmetric, so their second argument is checked
// too: directly, through a fold, and through one variable.
func symmetric(err error) []bool {
	msg := err.Error() // want `^error compared by its text;`
	return []bool{
		strings.EqualFold("x", err.Error()),                    // want `^error compared by its text;`
		strings.Compare("x", err.Error()) == 0,                 // want `^error compared by its text;`
		strings.EqualFold("eof", strings.ToLower(err.Error())), // want `^error compared by its text;`
		strings.Compare("x", msg) < 0,
	}
}

// Both arguments are Error() calls: each is reported.
func sameFold(a, b error) []bool {
	return []bool{
		strings.EqualFold(a.Error(), b.Error()),    // want `^error compared by its text;` `^error compared by its text;`
		strings.Compare(a.Error(), b.Error()) == 0, // want `^error compared by its text;` `^error compared by its text;`
	}
}

// One Error() call through a variable in both arguments is reported once.
func sameVar(err error) bool {
	msg := err.Error() // want `^error compared by its text;`
	return strings.EqualFold(msg, msg)
}

// One multi-value call passes both arguments; neither is an Error() call.
func spread(a, b error) bool {
	return strings.EqualFold(texts(a, b))
}

func texts(a, b error) (string, string) { return a.Error(), b.Error() }

// The other matchers' second argument searches for the error's text inside
// other text, which does not distinguish errors.
func secondArgument(err error) []bool {
	return []bool{
		strings.Contains("x", err.Error()),
		strings.ContainsAny("xy", err.Error()),
		strings.HasPrefix("x", err.Error()),
		strings.HasSuffix("x", err.Error()),
		strings.Index("x", err.Error()) >= 0,
	}
}

// Through strings.ToLower, ToUpper and TrimSpace, singly or nested.
func folded(err error) []bool {
	return []bool{
		strings.ToLower(err.Error()) == "eof",                           // want `^error compared by its text;`
		strings.HasPrefix(strings.ToUpper(err.Error()), "EOF"),          // want `^error compared by its text;`
		strings.ToLower(strings.TrimSpace(err.Error())) == "unexpected", // want `^error compared by its text;`
	}
}

func trimmedSwitch(err error) bool {
	switch strings.TrimSpace(err.Error()) { // want `^error compared by its text;`
	case "eof":
		return true
	}
	return false
}

// Through one local variable declared with := and never reassigned; the
// report is at the Error() call.
func viaVar(err error) bool {
	msg := err.Error() // want `^error compared by its text;`
	return msg == "not found"
}

func viaFoldedVar(err error) bool {
	msg := strings.ToLower(err.Error()) // want `^error compared by its text;`
	return strings.Contains(msg, "timeout")
}

func varThenFold(err error) bool {
	msg := err.Error() // want `^error compared by its text;`
	return strings.ToLower(msg) == "eof"
}

// A variable used twice is reported once, at its Error() call.
func varTwice(err error) bool {
	msg := err.Error() // want `^error compared by its text;`
	return msg == "a" || msg == "b"
}

func ifInit(err error) bool {
	if msg := err.Error(); msg == "a" { // want `^error compared by its text;`
		return true
	}
	return false
}

// A reassigned variable no longer holds only the error's text.
func reassigned(err error) bool {
	msg := err.Error()
	msg = strings.TrimPrefix(msg, "rpc error: ")
	return msg == "not found"
}

// One variable, not a chain of them.
func twoVars(err error) bool {
	msg := err.Error()
	m := msg
	return m == "not found"
}

// One of several variables a := declares.
func pair(err error) bool {
	msg, code := err.Error(), 500 // want `^error compared by its text;`
	return code == 500 && msg == "x"
}

// A := that redeclares msg assigns it, so msg holds two values.
func redeclared(err error) bool {
	msg, ok := lookup()
	msg, n := err.Error(), 1
	return ok && n == 1 && msg == "x"
}

func lookup() (string, bool) { return "", true }

// A var declaration is not a := declaration.
func varDecl(err error) bool {
	var msg = err.Error()
	return msg == "not found"
}

// A variable whose address is taken may be written through the pointer.
func addressed(err error) bool {
	msg := err.Error()
	p := &msg
	*p = "x"
	return msg == "not found"
}

// A concrete type's own Error method.
type codeError struct{ code int }

func (e *codeError) Error() string { return fmt.Sprintf("code %d", e.code) }

func isCode(e *codeError) bool {
	return e.Error() == "code 1" // want `^error compared by its text;`
}

type valueError struct{}

func (valueError) Error() string { return "value" }

func isValue(v valueError) bool {
	return v.Error() == "value" // want `^error compared by its text;`
}

// An interface that embeds error.
type coded interface {
	error
	Code() int
}

func isCoded(c coded) bool {
	return c.Error() == "x" // want `^error compared by its text;`
}

// A package-level function literal is checked too, with its own variables.
var isEOF = func(err error) bool {
	msg := err.Error() // want `^error compared by its text;`
	return msg == "EOF"
}

// A method named Error that is not error's: the type does not implement error.
type counter struct{}

func (counter) Error() int { return 0 }

func noErrors(c counter) bool {
	return c.Error() == 0
}

// Inside a method named Error, String or Format, the text is being built.
type wrapped struct{ err error }

func (w wrapped) Error() string {
	if w.err.Error() == "" {
		return "wrapped"
	}
	return "wrapped: " + w.err.Error()
}

func (w wrapped) String() string {
	if strings.HasPrefix(w.err.Error(), "rpc") {
		return "rpc"
	}
	return "other"
}

func (w wrapped) Format(f fmt.State, verb rune) {
	switch w.err.Error() {
	case "":
		fmt.Fprint(f, "wrapped")
	default:
		fmt.Fprint(f, func() string { return strings.ToLower(w.err.Error()) }() == "x")
	}
}

// Other methods are checked.
func (w wrapped) Is(target error) bool {
	return w.err.Error() == target.Error() // want `^error compared by its text;` `^error compared by its text;`
}

// A function, not a method, named String is checked.
func String(err error) bool {
	return err.Error() == "x" // want `^error compared by its text;`
}

// Building text from an error is not comparing it.
func describe(err error) string {
	if len(err.Error()) > 80 {
		return strings.TrimPrefix(err.Error(), "rpc error: ")
	}
	return "error: " + err.Error()
}

// Comparing errors, not text, is what the rule asks for.
func structured(err error) bool {
	var ce *codeError
	return errors.Is(err, errNotFound) || errors.As(err, &ce)
}
