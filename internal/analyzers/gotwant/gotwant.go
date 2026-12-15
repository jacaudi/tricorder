package gotwant

import (
	"errors"
	"go/ast"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/printf"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/printident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)

// Analyzer reports a test failure message that says expected or actual, or
// prints want before got.
var Analyzer = &analysis.Analyzer{
	Name: "gotwant",
	Doc: `reports a test failure message that says expected or actual, or prints want before got

Call of Error, Errorf, Fatal or Fatalf on a testing.T, testing.B or testing.TB
whose format (Errorf, Fatalf) or first operand (Error, Fatal) is a constant
string with (a) the whole word expected or actual, in any case, or (b) the first
whole word want before the first whole word got → one diagnostic per call, at
the call; (a) wins, naming the first of the two words in the text. A word is a
maximal run of letters, so unexpected and expectedValue are not words, and a
run followed by a dot and a letter is part of a file name (expected.txt) and
does not count. Non-constant messages, testify's assertions (testifylint
expected-actual covers them) and testing.F are not reported. Naming the
function under test is not checked (D168). Known false positive (D153): a
message that prints the got value first as "= %v" and adds a trailing
"(got …)", such as "state = %q, want %q (got %+v)"; suppress with
//nolint:tricorder // gotwant: <why>. Checks _test.go files only.

(Go test comments: got before want; Google style: got before want)`,
	URL:      rulesurl.TR("gotwant"),
	Requires: []*analysis.Analyzer{printf.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	res, ok := pass.ResultOf[printf.Analyzer].(*printf.Result)
	if !ok {
		return nil, errors.New("printf analyzer result missing")
	}
	for _, f := range scope.TestFiles(pass) {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || !isFailure(testident.Method(pass.TypesInfo, call)) {
				return true
			}
			pc, ok := printident.Split(pass.TypesInfo, res, call)
			if !ok {
				return true
			}
			msg := pc.Format // nil for Error and Fatal: their first operand is the message
			if msg == nil && len(pc.Operands) > 0 {
				msg = pc.Operands[0]
			}
			if text, ok := constident.String(pass.TypesInfo, msg); ok {
				if problem := wording(text); problem != "" {
					pass.Reportf(call.Pos(), "%s; print got before want, using the words got and want (Go test comments: got before want; Google style: got before want)", problem)
				}
			}
			return true
		})
	}
	return nil, nil
}

// isFailure reports whether name, a method of recv, is one of the four
// testing methods that report a failure with a message.
func isFailure(recv testident.Receiver, name string) bool {
	if recv != testident.T && recv != testident.B && recv != testident.TB {
		return false
	}
	switch name {
	case "Error", "Errorf", "Fatal", "Fatalf":
		return true
	default:
		return false
	}
}

// wording returns the fault of the failure message text, or "": it says
// expected or actual, naming the first of the two, which wins; or it has the
// word want before the word got, comparing the first of each.
func wording(text string) string {
	wantFirst, gotSeen := false, false
	for _, w := range words(text) {
		switch w = strings.ToLower(w); w {
		case "expected", "actual":
			return `failure message says "` + w + `"`
		case "want":
			wantFirst = wantFirst || !gotSeen // no got precedes this want
		case "got":
			gotSeen = true
		}
	}
	if wantFirst && gotSeen {
		return "failure message prints want before got"
	}
	return ""
}

// words returns the maximal runs of letters in s, except a run followed by a
// dot and a letter, which is part of a file name.
func words(s string) []string {
	var out []string
	for {
		i := strings.IndexFunc(s, unicode.IsLetter)
		if i < 0 {
			return out
		}
		s = s[i:]
		j := strings.IndexFunc(s, func(r rune) bool { return !unicode.IsLetter(r) })
		if j < 0 {
			j = len(s)
		}
		word := s[:j]
		s = s[j:]
		if after, ok := strings.CutPrefix(s, "."); ok {
			if r, _ := utf8.DecodeRuneInString(after); unicode.IsLetter(r) {
				continue
			}
		}
		out = append(out, word)
	}
}
