package tablerow

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)

// Analyzer reports a table row identified by its index and a func-typed row
// field the loop calls.
var Analyzer = &analysis.Analyzer{
	Name: "tablerow",
	Doc: `reports a table-driven test that identifies its rows by index or calls a func-typed row field

Range over a slice or array table (a literal of struct rows, written in the
range expression or held in a local variable with no other value) whose key
variable is used only in the arguments of a t, b or tb Error, Fatal, Log or
Skip call, or in the name argument of t.Run or b.Run → one diagnostic at the
key; a key with no uses, or one used anywhere else, is not reported, nor is
the key of a map table, which is the row's name. A field of a row struct
declared in the same file whose type is a function, when the loop body, or a
t.Run literal inside it, calls tt.<field> on the row variable → one diagnostic
per field, at its declaration; a row copy (tt := tt) is not resolved. Bool
fields that branch the loop are not reported. Checks _test.go files only.

(Go test comments: identify the input; Uber: test tables)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-tablerow",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	fields := map[token.Pos]bool{}
	for _, f := range scope.TestFiles(pass) {
		// ponytail: loops in package-level function literals are skipped; walk
		// the outermost function of any kind if one turns up.
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				rng, ok := n.(*ast.RangeStmt)
				if !ok {
					return true
				}
				tbl, ok := testident.TableOf(pass.TypesInfo, fn.Body, rng)
				if !ok {
					return true
				}
				if !tbl.IsMap {
					checkIndex(pass, rng, tbl)
				}
				checkFuncFields(pass, f, rng, tbl, fields)
				return true
			})
		}
	}
	return nil, nil
}

// checkIndex reports the key of rng when every use of it in the loop body is
// inside the arguments of a failure, log or skip call or the name of a
// subtest.
func checkIndex(pass *analysis.Pass, rng *ast.RangeStmt, tbl testident.Table) {
	if tbl.Key == nil {
		return
	}
	var uses []*ast.Ident
	var allowed []ast.Expr
	ast.Inspect(rng.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			if pass.TypesInfo.Uses[n] == tbl.Key {
				uses = append(uses, n)
			}
		case *ast.CallExpr:
			allowed = append(allowed, printedArgs(pass.TypesInfo, n)...)
		}
		return true
	})
	if len(uses) == 0 {
		return
	}
	for _, use := range uses {
		inside := func(arg ast.Expr) bool { return arg.Pos() <= use.Pos() && use.End() <= arg.End() }
		if !slices.ContainsFunc(allowed, inside) {
			return
		}
	}
	pass.Reportf(rng.Key.Pos(), "table row is identified by its index %s; print the inputs or name the row instead (Go test comments: identify the input)", tbl.Key.Name())
}

// printedArgs returns the arguments of call that only print or name: all of
// a t, b or tb Error*, Fatal*, Log* or Skip* call, the name of a Run call.
func printedArgs(info *types.Info, call *ast.CallExpr) []ast.Expr {
	recv, name := testident.Method(info, call)
	switch name {
	case "Error", "Errorf", "Fatal", "Fatalf", "Log", "Logf", "Skip", "Skipf":
		if recv != testident.F {
			return call.Args
		}
	case "Run":
		if len(call.Args) > 0 {
			return call.Args[:1]
		}
	}
	return nil
}

// checkFuncFields reports each func-typed field of the table's row struct,
// declared in file, that the loop body calls on the row variable. reported
// holds the fields already reported, since two loops may share a row type.
func checkFuncFields(pass *analysis.Pass, file *ast.File, rng *ast.RangeStmt, tbl testident.Table, reported map[token.Pos]bool) {
	if tbl.Value == nil {
		return
	}
	called := map[token.Pos]bool{}
	ast.Inspect(rng.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := ast.Unparen(sel.X).(*ast.Ident)
		if !ok || pass.TypesInfo.Uses[id] != tbl.Value {
			return true
		}
		if s := pass.TypesInfo.Selections[sel]; s != nil && s.Kind() == types.FieldVal {
			called[s.Obj().Pos()] = true
		}
		return true
	})
	for field := range tbl.Row.Fields() {
		if _, ok := field.Type().Underlying().(*types.Signature); !ok || !called[field.Pos()] || reported[field.Pos()] {
			continue
		}
		if pass.Fset.File(field.Pos()) != pass.Fset.File(file.Pos()) {
			continue
		}
		reported[field.Pos()] = true
		pass.Reportf(field.Pos(), "table field %s is a function the loop calls; put the logic in the loop or write separate tests (Uber: test tables)", field.Name())
	}
}
