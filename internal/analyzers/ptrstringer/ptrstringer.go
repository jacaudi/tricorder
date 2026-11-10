package ptrstringer

import (
	"errors"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/printf"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/printident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a value printed with fmt whose String or Error method is
// declared only on its pointer type.
var Analyzer = &analysis.Analyzer{
	Name: "ptrstringer",
	Doc: `reports a value printed with a String or Error method declared only on its pointer type, which fmt then skips; pass a pointer

Operand of a call that printf's analyzer classifies as a print or printf
function (fmt, log, testing, wrappers in any package) whose type is a named
type T, not a pointer or interface, with String() string or Error() string
only in *T's method set and no Format on T or *T, when fmt prints it through
that method: every operand of a print-kind call, or, with a constant format,
the operand of %s, %q, %x or %X (with or without #) or %v without # → pass a
pointer (&x when the operand is addressable); names Error when *T has both, as
fmt checks it first. Non-constant formats, %#v, %d, %T, %p and other verbs,
types whose underlying type is a map, chan or func (refrecv reports their
pointer receivers), calls inside T's own String, Error or Format method,
operands nested in slices, maps or structs, and slog are not reported;
_test.go files included

The value is printed without calling the method.

(Effective Go: printing)`,
	URL:      "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-ptrstringer",
	Requires: []*analysis.Analyzer{printf.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	res, ok := pass.ResultOf[printf.Analyzer].(*printf.Result)
	if !ok {
		return nil, errors.New("printf analyzer result missing")
	}
	info := pass.TypesInfo
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			own := ownType(info, decl)
			ast.Inspect(decl, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if pc, ok := printident.Split(info, res, call); ok {
					for _, op := range printed(info, pc) {
						check(pass, call, pc.Fn, op, own)
					}
				}
				return true
			})
		}
	}
	return nil, nil
}

// ownType returns the type whose String, Error or Format method decl is, as
// its generic origin, or nil. Inside one, printing the type's value without
// the method is how the method avoids recursing.
func ownType(info *types.Info, decl ast.Decl) *types.Named {
	fn, ok := decl.(*ast.FuncDecl)
	if !ok || fn.Recv == nil {
		return nil
	}
	switch fn.Name.Name {
	case "String", "Error", "Format":
	default:
		return nil
	}
	obj, ok := info.Defs[fn.Name].(*types.Func)
	if !ok {
		return nil
	}
	t := obj.Signature().Recv().Type()
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return nil
	}
	return named.Origin()
}

// printed returns the operands of pc that fmt prints through a String or
// Error method: every operand of a print-kind call, or, for a constant
// format, each operand a %s, %q, %x or %X directive (with or without #) or a
// %v without # takes. Only %#v takes the GoStringer path instead
// (fmt/print.go:638).
func printed(info *types.Info, pc printident.Call) []ast.Expr {
	if pc.Kind == printf.KindPrint {
		return pc.Operands
	}
	format, ok := constident.String(info, pc.Format)
	if !ok {
		return nil
	}
	verbs, ok := printident.Verbs(format, len(pc.Operands))
	if !ok {
		return nil
	}
	var ops []ast.Expr
	seen := map[int]bool{}
	for _, v := range verbs {
		switch {
		case v.R == 's', v.R == 'q', v.R == 'x', v.R == 'X', v.R == 'v' && !v.Sharp:
			if !seen[v.Arg] {
				seen[v.Arg] = true
				ops = append(ops, pc.Operands[v.Arg])
			}
		}
	}
	return ops
}

// check reports op, an operand fn prints through its String or Error
// method, when its type T is named, not a pointer, interface, map, chan or
// func type, and not own, and only *T's method set has that method, with no
// Format method on T or *T.
func check(pass *analysis.Pass, call *ast.CallExpr, fn *types.Func, op ast.Expr, own *types.Named) {
	info := pass.TypesInfo
	named, ok := types.Unalias(info.TypeOf(op)).(*types.Named)
	if !ok || named.Origin() == own {
		return
	}
	switch named.Underlying().(type) {
	case *types.Interface, *types.Pointer, *types.Map, *types.Chan, *types.Signature:
		return
	}
	ptr := types.NewPointer(named)
	method := printident.TextMethod(ptr)
	if method == "" || printident.TextMethod(named) != "" || types.NewMethodSet(ptr).Lookup(nil, "Format") != nil {
		return
	}
	callee := exprident.Print(ast.Unparen(call.Fun))
	if callee == "…" {
		callee = fn.Name()
	}
	fix := "pass a pointer to it"
	x := ast.Unparen(op)
	if star, ok := x.(*ast.StarExpr); ok {
		fix = "pass " + exprident.Print(star.X)
	} else if info.Types[op].Addressable() {
		fix = "pass &" + exprident.Print(x)
	}
	t := types.TypeString(named, types.RelativeTo(pass.Pkg))
	pass.Reportf(op.Pos(), "%s is a %s value, but %s is declared on *%s, so %s prints it without calling %s; %s (Effective Go: printing)",
		exprident.Print(op), t, method, t, callee, method, fix)
}
