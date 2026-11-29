package objident

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportObjects reports, at every call, which builtin or package-level
// function Builtin and PkgFunc find for it, and at every constant's value,
// whether Predeclared finds iota. analysistest checks all three.
var reportObjects = &analysis.Analyzer{
	Name: "reportobjects",
	Doc:  "reports what objident finds for each call and each constant value",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CallExpr:
					pass.Reportf(n.Pos(), "%s", callee(pass.TypesInfo, n))
				case *ast.GenDecl:
					if n.Tok == token.CONST {
						reportIota(pass, n)
					}
				}
				return true
			})
		}
		return nil, nil
	},
}

// callee names what Builtin and PkgFunc find for call.
func callee(info *types.Info, call *ast.CallExpr) string {
	for _, name := range []string{"panic", "recover", "append"} {
		if Builtin(info, call, name) {
			return "builtin " + name
		}
	}
	for _, path := range []string{"fmt", "a/other"} {
		if name := PkgFunc(info, call, path); name != "" {
			return path + " " + name
		}
	}
	return "neither"
}

// reportIota reports, at each value in the constant declaration gd, whether
// Predeclared finds iota.
func reportIota(pass *analysis.Pass, gd *ast.GenDecl) {
	for _, spec := range gd.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for _, value := range vs.Values {
			if Predeclared(pass.TypesInfo, value, "iota") {
				pass.Reportf(value.Pos(), "iota")
			} else {
				pass.Reportf(value.Pos(), "not iota")
			}
		}
	}
}

// reportVisible reports, at every return statement, which of new, clear and
// nosuch PredeclaredAt finds to be the builtin there. nosuch is not
// predeclared, so it is never listed.
var reportVisible = &analysis.Analyzer{
	Name: "reportvisible",
	Doc:  "reports which predeclared names PredeclaredAt finds at each return",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if ret, ok := n.(*ast.ReturnStmt); ok {
					var names []string
					for _, name := range []string{"new", "clear", "nosuch"} {
						if PredeclaredAt(pass.Pkg.Scope().Innermost(ret.Pos()), ret.Pos(), name) {
							names = append(names, name)
						}
					}
					pass.Reportf(ret.Pos(), "visible: %s", strings.Join(names, " "))
				}
				return true
			})
		}
		return nil, nil
	},
}

// reportPackage reports, at every return statement, whether PackageAt finds
// that cmp written there would mean the standard library's cmp.
var reportPackage = &analysis.Analyzer{
	Name: "reportpackage",
	Doc:  "reports whether PackageAt finds cmp usable at each return",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if ret, ok := n.(*ast.ReturnStmt); ok {
					if PackageAt(pass.Pkg, ret.Pos(), "cmp") {
						pass.Reportf(ret.Pos(), "cmp usable")
					} else {
						pass.Reportf(ret.Pos(), "cmp not usable")
					}
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestPackageAt(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "pkgat"), reportPackage, "./...")
}

func TestPackageAtOutsideAnyScope(t *testing.T) {
	if PackageAt(types.NewPackage("p", "p"), token.NoPos, "cmp") {
		t.Error(`PackageAt(empty package, NoPos, "cmp") = true, want false: no scope holds the position`)
	}
}

func TestPredeclaredAt(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "at"), reportVisible, "./...")
}

func TestPredeclaredAtOutsideAnyScope(t *testing.T) {
	sc := types.NewPackage("p", "p").Scope().Innermost(token.NoPos) // nil: no scope holds NoPos
	if PredeclaredAt(sc, token.NoPos, "new") {
		t.Error(`PredeclaredAt(nil scope, NoPos, "new") = true, want false: no scope holds the position`)
	}
}

func TestObjects(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportObjects, "./...")
}

func TestUnknownName(t *testing.T) {
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
	id := ast.NewIdent("nosuch")
	if Predeclared(info, id, "nosuch") {
		t.Error(`Predeclared(info, nosuch, "nosuch") = true, want false: nosuch is not predeclared`)
	}
	if Builtin(info, &ast.CallExpr{Fun: id}, "nosuch") {
		t.Error(`Builtin(info, nosuch(), "nosuch") = true, want false: nosuch is not predeclared`)
	}
}

// reportValues reports, at every function declaration, whether UsedAsValues
// finds it used as a value.
var reportValues = &analysis.Analyzer{
	Name: "reportvalues",
	Doc:  "reports what UsedAsValues finds for each function declaration",
	Run: func(pass *analysis.Pass) (any, error) {
		used := UsedAsValues(pass.TypesInfo, pass.Files)
		for _, f := range pass.Files {
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				if used[pass.TypesInfo.Defs[fn.Name]] {
					pass.Reportf(fn.Name.Pos(), "used as a value")
				} else {
					pass.Reportf(fn.Name.Pos(), "called only")
				}
			}
		}
		return nil, nil
	},
}

func TestUsedAsValues(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "values"), reportValues, "./...")
}

// reportGoOnly reports, at every function declaration, whether GoOnly finds
// it referenced only as the function a go statement starts.
var reportGoOnly = &analysis.Analyzer{
	Name: "reportgoonly",
	Doc:  "reports what GoOnly finds for each function declaration",
	Run: func(pass *analysis.Pass) (any, error) {
		only := GoOnly(pass.TypesInfo, pass.Files)
		for _, f := range pass.Files {
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				if only[pass.TypesInfo.Defs[fn.Name]] {
					pass.Reportf(fn.Name.Pos(), "go only")
				} else {
					pass.Reportf(fn.Name.Pos(), "referenced otherwise")
				}
			}
		}
		return nil, nil
	},
}

func TestGoOnly(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "goonly"), reportGoOnly, "./...")
}

// reportConsts reports, at every call of probe, the constant Const finds for
// its argument, or none.
var reportConsts = &analysis.Analyzer{
	Name: "reportconsts",
	Doc:  "reports what Const finds for the argument of each probe call",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || !isProbe(call) {
					return true
				}
				if k := Const(pass.TypesInfo, call.Args[0]); k != nil {
					pass.Reportf(call.Pos(), "const %s", k.Name())
				} else {
					pass.Reportf(call.Pos(), "none")
				}
				return true
			})
		}
		return nil, nil
	},
}

// isProbe reports whether call is a call of the function probe.
func isProbe(call *ast.CallExpr) bool {
	id, ok := call.Fun.(*ast.Ident)
	return ok && id.Name == "probe"
}

func TestConst(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "consts"), reportConsts, "./...")
}
