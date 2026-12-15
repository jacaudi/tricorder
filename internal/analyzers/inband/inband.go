package inband

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports -1 or "" returned to signal failure.
var Analyzer = &analysis.Analyzer{
	Name: "inband",
	Doc: `reports -1 or "" returned under an error or ok guard instead of an error or ok result

-1 or "" returned as the one integer or string result, at the top level of an
if e != nil (e implementing error) or if !ok body; comparator-shaped functions
and _test.go files skipped

(Google style: in-band errors)`,
	URL: rulesurl.TR("inband"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	for _, f := range scope.Files(pass, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch fn := n.(type) {
			case *ast.FuncDecl:
				if obj, ok := info.Defs[fn.Name].(*types.Func); ok && fn.Body != nil {
					check(pass, obj.Signature(), fn.Body)
				}
			case *ast.FuncLit:
				if sig, ok := info.TypeOf(fn).(*types.Signature); ok {
					check(pass, sig, fn.Body)
				}
			}
			return true
		})
	}
	return nil, nil
}

// check reports, in a function with signature sig and body body, each
// return of the in-band value for its one result that is a top-level
// statement of an if guarded by e != nil or !ok. Function literals in body
// are functions of their own; run checks them.
func check(pass *analysis.Pass, sig *types.Signature, body *ast.BlockStmt) {
	if sig.Results().Len() != 1 || comparator(sig) {
		return
	}
	want, text, ok := sentinel(sig.Results().At(0).Type())
	if !ok {
		return
	}
	info := pass.TypesInfo
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.IfStmt:
			if !guard(info, n.Cond) {
				return true
			}
			for _, stmt := range n.Body.List {
				ret, ok := stmt.(*ast.ReturnStmt)
				if !ok || len(ret.Results) != 1 {
					continue
				}
				if v := info.Types[ret.Results[0]].Value; v != nil && v.Kind() == want.Kind() && constant.Compare(v, token.EQL, want) {
					pass.Reportf(ret.Pos(), "returns %s to signal failure in band; add an error or ok result so callers can't mistake it for a value (Google style: in-band errors)", text)
				}
			}
		}
		return true
	})
}

// comparator reports whether sig has a comparison function's shape: two
// parameters of identical type and an int result, where -1 means "less".
func comparator(sig *types.Signature) bool {
	params := sig.Params()
	return params.Len() == 2 && types.Identical(params.At(0).Type(), params.At(1).Type()) &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int])
}

// sentinel returns the in-band failure value for a result of type t, and
// its text for the message: -1 for an integer type, "" for a string type.
func sentinel(t types.Type) (constant.Value, string, bool) {
	basic, ok := t.Underlying().(*types.Basic)
	switch {
	case !ok:
		return nil, "", false
	case basic.Info()&types.IsInteger != 0:
		return constant.MakeInt64(-1), "-1", true
	case basic.Info()&types.IsString != 0:
		return constant.MakeString(""), `""`, true
	}
	return nil, "", false
}

// guard reports whether cond is exactly e != nil, for an e whose type
// implements error, or exactly !ok, for a variable ok, which ! makes boolean.
func guard(info *types.Info, cond ast.Expr) bool {
	switch c := ast.Unparen(cond).(type) {
	case *ast.BinaryExpr:
		return c.Op == token.NEQ && objident.Predeclared(info, ast.Unparen(c.Y), "nil") && typeident.ImplementsError(info.TypeOf(c.X))
	case *ast.UnaryExpr:
		id, ok := ast.Unparen(c.X).(*ast.Ident)
		if !ok || c.Op != token.NOT {
			return false
		}
		_, ok = info.Uses[id].(*types.Var)
		return ok
	}
	return false
}
