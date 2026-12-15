package integtag

import (
	"go/ast"
	"go/build/constraint"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports an _integration_test.go file whose //go:build line does not
// require the integration tag. A file with only a legacy // +build line is
// reported too: go-standards §8.1 requires the //go:build form, which gofmt has
// written since Go 1.17.
var Analyzer = &analysis.Analyzer{
	Name: "integtag",
	Doc: `reports an _integration_test.go file whose //go:build line does not require the integration tag

_integration_test.go file whose //go:build line does not require the
integration tag (a legacy // +build line alone is reported: go-standards §8.1
requires the //go:build form)

(go-standards §8.1)`,
	URL: rulesurl.TR("integtag"),
	Run: run,
}

const (
	fileSuffix     = "_integration_test.go"
	integrationTag = "integration"

	// maxOtherTags bounds requiresTag's 2^n evaluation.
	maxOtherTags = 12
)

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		name := pass.Fset.Position(f.Package).Filename
		if strings.HasSuffix(name, fileSuffix) && !constrained(f) {
			pass.Reportf(f.Package, "integration test file lacks a //go:build integration constraint; add it so go test ./... skips it (go-standards §8.1)")
		}
	}
	return nil, nil
}

// constrained reports whether f has a //go:build line before its package
// clause that requires the integration tag. A line that does not parse
// counts as requiring it: the go command rejects such a file before any
// analyzer runs.
func constrained(f *ast.File) bool {
	for _, group := range f.Comments {
		if group.Pos() > f.Package {
			break
		}
		for _, c := range group.List {
			if !constraint.IsGoBuild(c.Text) {
				continue
			}
			expr, err := constraint.Parse(c.Text)
			return err != nil || requiresTag(expr, integrationTag)
		}
	}
	return false
}

// requiresTag reports whether expr is false whenever tag is false, whatever
// the other tags in expr are. With more than maxOtherTags other tags it
// reports true without evaluating them.
func requiresTag(expr constraint.Expr, tag string) bool {
	var others []string
	// Eval calls its func for every tag in expr; it never short-circuits.
	expr.Eval(func(t string) bool {
		if t != tag && !slices.Contains(others, t) {
			others = append(others, t)
		}
		return false
	})
	if len(others) > maxOtherTags {
		return true
	}
	for mask := range 1 << len(others) {
		satisfied := expr.Eval(func(t string) bool {
			i := slices.Index(others, t)
			return i >= 0 && mask&(1<<i) != 0
		})
		if satisfied {
			return false
		}
	}
	return true
}
