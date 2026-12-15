package xtestfunc

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)

// external is the suffix of an external test package's name.
const external = "_test"

// Analyzer reports a test function in an external test package.
var Analyzer = &analysis.Analyzer{
	Name: "xtestfunc",
	Doc: `reports a Test, Benchmark or Fuzz function in an external test package

A top-level function that go test runs, by its name and its single *testing.T,
*testing.B or *testing.F parameter, declared in a _test.go file of an external
test package (package p_test) → one diagnostic at its name, asking for it to
move into package p next to the code. Only Example functions stay external,
since they render with the package qualifier. TestMain, which takes a
*testing.M, helpers and methods are not tests. Generated files are skipped.

Known false positive: an external test needed to break an import cycle, when the
test imports a package that imports p; suppress it with
//nolint:tricorder // xtestfunc: <why>.

(go-standards §8.1)`,
	URL: rulesurl.TR("xtestfunc"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		if !strings.HasSuffix(f.Name.Name, external) {
			continue
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && isTest(pass.TypesInfo, fn) {
				pass.Reportf(fn.Name.Pos(), "%s is in the external test package %s; move it into package %s next to the code, keeping only Example functions external (go-standards §8.1)", fn.Name.Name, f.Name.Name, strings.TrimSuffix(f.Name.Name, external))
			}
		}
	}
	return nil, nil
}

// isTest reports whether fn is a function go test runs: a Test, Benchmark or
// Fuzz name with the matching testing type as its one parameter.
func isTest(info *types.Info, fn *ast.FuncDecl) bool {
	if fn.Recv != nil {
		return false
	}
	obj, ok := info.Defs[fn.Name].(*types.Func)
	if !ok || obj.Signature().Params().Len() != 1 {
		return false
	}
	name, param := fn.Name.Name, obj.Signature().Params().At(0).Type()
	return testident.IsTestName(name, "Test") && testident.IsPtr(param, testident.T) ||
		testident.IsTestName(name, "Benchmark") && testident.IsPtr(param, testident.B) ||
		testident.IsTestName(name, "Fuzz") && testident.IsPtr(param, testident.F)
}
