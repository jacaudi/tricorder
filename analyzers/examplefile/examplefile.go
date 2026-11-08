package examplefile

import (
	"go/ast"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// prefix starts the name of an example function.
const prefix = "Example"

// Analyzer reports an Example function in a non-test file.
var Analyzer = &analysis.Analyzer{
	Name: "examplefile",
	Doc: `reports an Example function in a production file

A top-level function named Example, Example_<suffix> or Example<Upper>…, with no
receiver, type parameters, parameters or results, in a non-test file → one
diagnostic at its name. The name is matched as go test matches it: after
Example, the name ends or continues with a rune that is not a lower-case
letter (cmd/go/internal/load.isTest; go/doc.Examples also skips a function with
parameters, results or no body). Generated files are skipped. Test files are
not read. Whether a package has examples is not checked.

(Google style: examples)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-examplefile",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && isExample(fn) {
				pass.Reportf(fn.Name.Pos(), "example %s is in a production file; move it to a _test.go file (Google style: examples)", fn.Name.Name)
			}
		}
	}
	return nil, nil
}

// isExample reports whether fn is a function go test would treat as an example
// if it lived in a _test.go file.
func isExample(fn *ast.FuncDecl) bool {
	if fn.Recv != nil || fn.Type.TypeParams != nil || fn.Body == nil {
		return false
	}
	if len(fn.Type.Params.List) != 0 || fn.Type.Results != nil && len(fn.Type.Results.List) != 0 {
		return false
	}
	rest, ok := strings.CutPrefix(fn.Name.Name, prefix)
	if !ok {
		return false
	}
	if rest == "" {
		return true
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return !unicode.IsLower(r)
}
