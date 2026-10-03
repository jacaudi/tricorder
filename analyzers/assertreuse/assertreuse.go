package assertreuse

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
	"github.com/jacaudi/tricorder/internal/varident"
)

// Analyzer reports testify assertion objects bound to a parent test and
// used inside a t.Run subtest.
var Analyzer = &analysis.Analyzer{
	Name: "assertreuse",
	Doc:  "reports an assert.New(t) or require.New(t) value bound to a parent test and used inside a t.Run subtest (go-standards §8.2)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-assertreuse",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		for _, decl := range f.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil {
				checkFunc(pass, fd.Body)
			}
		}
	}
	return nil, nil
}

// checkFunc checks every subtest literal in body, a function declaration's
// body. A reference that is the first one in two nested subtests is reported
// once.
func checkFunc(pass *analysis.Pass, body *ast.BlockStmt) {
	reported := map[token.Pos]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if lit := subtest(pass.TypesInfo, call); lit != nil {
			checkSubtest(pass, body, lit, reported)
		}
		return true
	})
}

// subtest returns the function literal call runs as a subtest: the second
// argument of Run on a testing.T. It returns nil for any other call.
func subtest(info *types.Info, call *ast.CallExpr) *ast.FuncLit {
	recv, name := testident.Method(info, call)
	// t.Run(namedCase()) passes both arguments as one multi-value call.
	if recv != testident.T || name != "Run" || len(call.Args) != 2 {
		return nil
	}
	lit, _ := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	return lit
}

// checkSubtest reports the first reference inside lit to each variable whose
// only assignment in body binds it to a test other than lit's own.
func checkSubtest(pass *analysis.Pass, body *ast.BlockStmt, lit *ast.FuncLit, reported map[token.Pos]bool) {
	own := ownT(pass.TypesInfo, lit)
	seen := map[*types.Var]bool{}
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, ok := pass.TypesInfo.Uses[id].(*types.Var)
		if !ok || seen[v] {
			return true
		}
		seen[v] = true
		pkgPath, parent := binding(pass.TypesInfo, varident.SoleValue(pass.TypesInfo, body, v))
		if parent == nil || parent == own || reported[id.Pos()] {
			return true
		}
		reported[id.Pos()] = true
		if pkgPath == testident.RequirePath {
			pass.Reportf(id.Pos(), "%s is bound to the parent test; a failure inside this t.Run stops the subtest and the rest of the parent, and is reported against the parent, so call require.New(t) inside the closure (samber testing)", v.Name())
		} else {
			pass.Reportf(id.Pos(), "%s is bound to the parent test; failures inside this t.Run are reported against the parent and the subtest shows PASS, so call assert.New(t) inside the closure (samber testing)", v.Name())
		}
		return true
	})
}

// ownT returns lit's first parameter, the subtest's own *testing.T, or nil
// when it has no name.
func ownT(info *types.Info, lit *ast.FuncLit) types.Object {
	first := lit.Type.Params.List[0]
	if len(first.Names) == 0 {
		return nil
	}
	return info.Defs[first.Names[0]]
}

// binding returns testify's package path and the parameter p when value is
// assert.New(p) or require.New(p) and p is a *testing.T parameter. Otherwise
// parent is nil. value may be nil.
func binding(info *types.Info, value ast.Expr) (pkgPath string, parent types.Object) {
	call, ok := ast.Unparen(value).(*ast.CallExpr)
	if !ok {
		return "", nil
	}
	pkgPath = newAssertions(info, call)
	if pkgPath == "" {
		return "", nil
	}
	id, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
	if !ok {
		return "", nil
	}
	p, ok := info.Uses[id].(*types.Var)
	if !ok || p.Kind() != types.ParamVar || !testident.IsPtr(p.Type(), testident.T) {
		return "", nil
	}
	return pkgPath, p
}

// newAssertions returns the package path of testify's assert or require when
// call is that package's New function, and "" otherwise.
func newAssertions(info *types.Info, call *ast.CallExpr) string {
	for _, path := range []string{testident.AssertPath, testident.RequirePath} {
		if objident.PkgFunc(info, call, path) == "New" {
			return path
		}
	}
	return ""
}
