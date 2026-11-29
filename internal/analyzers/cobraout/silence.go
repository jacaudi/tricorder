package cobraout

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/varident"
)

const silenceUsage = "SilenceUsage"

// checkSilence reports each Execute call on a command whose construction
// can be followed and never sets SilenceUsage to true.
func checkSilence(pass *analysis.Pass, files []*ast.File) {
	decls := objident.FuncDecls(pass.TypesInfo, files)
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Body != nil {
					checkFunc(pass, decls, n.Body)
				}
				return false
			case *ast.FuncLit:
				checkFunc(pass, decls, n.Body)
				return false
			}
			return true
		})
	}
}

// checkFunc checks the Execute calls whose innermost enclosing function has
// the body caller (design D99). A function literal inside it is checked as
// its own caller.
func checkFunc(pass *analysis.Pass, decls map[*types.Func]*ast.FuncDecl, caller *ast.BlockStmt) {
	ast.Inspect(caller, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			checkFunc(pass, decls, n.Body)
			return false
		case *ast.CallExpr:
			checkExecute(pass, decls, caller, n)
		}
		return true
	})
}

func checkExecute(pass *analysis.Pass, decls map[*types.Func]*ast.FuncDecl, caller *ast.BlockStmt, call *ast.CallExpr) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || !isExecute(sel.Sel.Name) || !cobraident.IsCommand(pass.TypesInfo.TypeOf(sel.X)) {
		return
	}
	lits, builder := resolve(pass, decls, caller, sel.X)
	if len(lits) == 0 || allSilenced(pass, lits) {
		return
	}
	// The field object identifies cobra.Command's SilenceUsage however it is
	// selected, a struct that embeds the command included.
	field, _, _ := types.LookupFieldOrMethod(pass.TypesInfo.TypeOf(sel.X), true, pass.Pkg, silenceUsage)
	if setsSilenceUsage(pass, caller, field) || (builder != caller && setsSilenceUsage(pass, builder, field)) {
		return
	}
	pass.Reportf(sel.Sel.Pos(), "root command runs without SilenceUsage; set SilenceUsage: true so runtime errors don't print usage (go-standards §6.3)")
}

// isExecute reports whether name is one of cobra.Command's Execute methods.
func isExecute(name string) bool {
	switch name {
	case "Execute", "ExecuteC", "ExecuteContext", "ExecuteContextC":
		return true
	default:
		return false
	}
}

// resolve returns the command literals root may hold and the body of the
// function that builds them. root is either a call to a function declared in
// decls, or a variable whose only assignment in caller is a command literal
// or such a call. Anything else (a parameter, a field, a constructor from
// another package, a variable that is passed to a call) resolves to no
// literals.
func resolve(pass *analysis.Pass, decls map[*types.Func]*ast.FuncDecl, caller *ast.BlockStmt, root ast.Expr) (lits []*ast.CompositeLit, builder *ast.BlockStmt) {
	if id, ok := ast.Unparen(root).(*ast.Ident); ok {
		v, isVar := pass.TypesInfo.Uses[id].(*types.Var)
		if !isVar || passedToCall(pass.TypesInfo, caller, v) {
			return nil, nil
		}
		root = varident.SoleValue(pass.TypesInfo, caller, v)
		if lit := commandLit(pass, root); lit != nil {
			return []*ast.CompositeLit{lit}, caller
		}
	}
	call, ok := ast.Unparen(root).(*ast.CallExpr)
	if !ok {
		return nil, nil
	}
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok {
		return nil, nil
	}
	// fn is declared elsewhere, or has no body, when decls does not hold it.
	fd := decls[fn]
	if fd == nil {
		return nil, nil
	}
	return returnedLits(pass, fd.Body), fd.Body
}

// returnedLits returns the command literals body's return statements return,
// each directly or through a variable whose only assignment in body is the
// literal. It returns nil when any return statement returns something else,
// or a variable that body passes to a call.
// Return statements of nested function literals are not body's.
func returnedLits(pass *analysis.Pass, body *ast.BlockStmt) []*ast.CompositeLit {
	var lits []*ast.CompositeLit
	resolved := true
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			lit := returnedLit(pass, body, n)
			if lit == nil {
				resolved = false
				return false
			}
			lits = append(lits, lit)
		}
		return resolved
	})
	if !resolved {
		return nil
	}
	return lits
}

// returnedLit returns the command literal ret returns, or nil.
func returnedLit(pass *analysis.Pass, body *ast.BlockStmt, ret *ast.ReturnStmt) *ast.CompositeLit {
	if len(ret.Results) != 1 {
		return nil
	}
	result := ret.Results[0]
	if id, ok := ast.Unparen(result).(*ast.Ident); ok {
		v, isVar := pass.TypesInfo.Uses[id].(*types.Var)
		if !isVar || passedToCall(pass.TypesInfo, body, v) {
			return nil
		}
		result = varident.SoleValue(pass.TypesInfo, body, v)
	}
	return commandLit(pass, result)
}

// passedToCall reports whether v is an argument of any call in body: calls
// in nested function literals, conversions and builtin calls included. The
// callee may set SilenceUsage on the command, so v is not followed (design
// D105). A method call on v does not pass it.
func passedToCall(info *types.Info, body *ast.BlockStmt, v *types.Var) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if ok && slices.ContainsFunc(call.Args, func(arg ast.Expr) bool {
			id, isIdent := ast.Unparen(arg).(*ast.Ident)
			return isIdent && info.Uses[id] == v
		}) {
			found = true
		}
		return !found
	})
	return found
}

// commandLit returns e as a cobra.Command composite literal, looking through
// parentheses and a leading &, or nil when e is nil or anything else.
func commandLit(pass *analysis.Pass, e ast.Expr) *ast.CompositeLit {
	e = ast.Unparen(e)
	if addr, ok := e.(*ast.UnaryExpr); ok && addr.Op == token.AND {
		e = ast.Unparen(addr.X)
	}
	lit, ok := e.(*ast.CompositeLit)
	if !ok || !cobraident.IsCommand(pass.TypesInfo.TypeOf(lit)) {
		return nil
	}
	return lit
}

// allSilenced reports whether every literal sets SilenceUsage to the
// constant true.
func allSilenced(pass *analysis.Pass, lits []*ast.CompositeLit) bool {
	for _, lit := range lits {
		if !silenced(pass, lit) {
			return false
		}
	}
	return true
}

func silenced(pass *analysis.Pass, lit *ast.CompositeLit) bool {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := kv.Key.(*ast.Ident); ok && key.Name == silenceUsage {
			return constident.IsTrue(pass.TypesInfo, kv.Value)
		}
	}
	return false
}

// setsSilenceUsage reports whether body assigns the constant true to field,
// cobra.Command's SilenceUsage, outside nested function literals.
func setsSilenceUsage(pass *analysis.Pass, body *ast.BlockStmt, field types.Object) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			if n.Tok != token.ASSIGN || len(n.Lhs) != len(n.Rhs) {
				return true
			}
			for i, lhs := range n.Lhs {
				sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr)
				if ok && pass.TypesInfo.Uses[sel.Sel] == field && constident.IsTrue(pass.TypesInfo, n.Rhs[i]) {
					found = true
				}
			}
		}
		return !found
	})
	return found
}
