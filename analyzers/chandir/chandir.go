package chandir

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports chan T parameters used in only one direction.
var Analyzer = &analysis.Analyzer{
	Name: "chandir",
	Doc:  "reports a bidirectional channel parameter used in only one direction (go-standards §13)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-chandir",
	Run:  run,
}

type usage struct{ sends, recvs, other int }

func run(pass *analysis.Pass) (any, error) {
	// Value uses are collected from every file, generated ones included: a
	// function referenced only from generated code still has a forced signature.
	asValue := funcsUsedAsValues(pass, pass.Files)
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || asValue[pass.TypesInfo.Defs[fn.Name]] {
				continue
			}
			checkFunc(pass, fn)
		}
	}
	return nil, nil
}

// funcsUsedAsValues returns the declared functions and methods referenced
// anywhere other than as the callee of a call: their signatures may be
// forced by a func type, so the parameter direction is not theirs to change.
// Uses are keyed by Origin so a use of an instantiated generic function or
// method matches its declaration.
func funcsUsedAsValues(pass *analysis.Pass, files []*ast.File) map[types.Object]bool {
	callees := map[*ast.Ident]bool{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if id := calleeName(call.Fun); id != nil {
					callees[id] = true
				}
			}
			return true
		})
	}
	used := map[types.Object]bool{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok || callees[id] {
				return true
			}
			if fn, ok := pass.TypesInfo.Uses[id].(*types.Func); ok {
				used[fn.Origin()] = true
			}
			return true
		})
	}
	return used
}

// calleeName returns the identifier naming the called function in f(),
// pkg.F(), x.M(), f[T]() and x.M[T](), looking through parentheses.
func calleeName(fun ast.Expr) *ast.Ident {
	fun = ast.Unparen(fun)
	switch idx := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(idx.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(idx.X)
	}
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		return sel.Sel
	}
	id, _ := fun.(*ast.Ident)
	return id
}

func checkFunc(pass *analysis.Pass, fn *ast.FuncDecl) {
	for _, field := range fn.Type.Params.List {
		ch, ok := types.Unalias(pass.TypesInfo.TypeOf(field.Type)).(*types.Chan)
		if !ok || ch.Dir() != types.SendRecv {
			continue
		}
		for _, name := range field.Names {
			obj := pass.TypesInfo.Defs[name]
			if obj == nil || name.Name == "_" {
				continue
			}
			u := classify(pass, fn.Body, obj)
			if u.other > 0 || (u.sends == 0) == (u.recvs == 0) {
				continue
			}
			elem := types.TypeString(ch.Elem(), types.RelativeTo(pass.Pkg))
			if u.sends > 0 {
				pass.Reportf(name.Pos(), "channel parameter %s is only sent on; declare it chan<- %s (go-standards §13)", name.Name, elem)
			} else {
				pass.Reportf(name.Pos(), "channel parameter %s is only received from; declare it <-chan %s (go-standards §13)", name.Name, elem)
			}
		}
	}
}

// classify counts how obj is used in body. Any use it cannot place as a send,
// a receive, or a neutral len/cap counts as other.
func classify(pass *analysis.Pass, body *ast.BlockStmt, obj types.Object) usage {
	var u usage
	var stack []ast.Node
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if id, ok := n.(*ast.Ident); ok && pass.TypesInfo.Uses[id] == obj {
			place(pass, &u, id, stack)
		}
		stack = append(stack, n)
		return true
	})
	return u
}

func place(pass *analysis.Pass, u *usage, id *ast.Ident, stack []ast.Node) {
	for _, anc := range stack {
		if _, ok := anc.(*ast.FuncLit); ok {
			u.other++ // captured by a closure: direction unknown
			return
		}
	}
	switch parent := stack[len(stack)-1].(type) {
	case *ast.SendStmt:
		if parent.Chan == id {
			u.sends++
			return
		}
	case *ast.UnaryExpr:
		if parent.Op == token.ARROW {
			u.recvs++
			return
		}
	case *ast.RangeStmt:
		if parent.X == id {
			u.recvs++
			return
		}
	case *ast.CallExpr:
		if b, ok := pass.TypesInfo.Uses[calleeIdent(parent)].(*types.Builtin); ok && len(parent.Args) == 1 {
			switch b.Name() {
			case "close":
				u.sends++
				return
			case "len", "cap":
				return
			}
		}
	}
	u.other++
}

func calleeIdent(call *ast.CallExpr) *ast.Ident {
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	return id
}
