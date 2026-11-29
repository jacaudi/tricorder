package stmtident

import (
	"go/ast"
	"go/token"
	"go/types"
	"iter"
	"slices"

	"golang.org/x/tools/go/ast/astutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/testident"
)

// FirstExit returns the first exit in stmt (Exit), in source order, nested
// anywhere but in a function literal, that owned accepts, and its kind. owned
// gets the exit and the nodes enclosing it inside stmt.
func FirstExit(info *types.Info, stmt ast.Stmt, owned func(n ast.Node, stack []ast.Node) bool) (ast.Node, string) {
	var (
		found ast.Node
		kind  string
		stack []ast.Node // the nodes inside stmt enclosing the one visited
	)
	ast.Inspect(stmt, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if _, ok := n.(*ast.FuncLit); ok || found != nil {
			return false
		}
		if k, ok := Exit(info, n, stack); ok && owned(n, stack) {
			found, kind = n, k
			return false
		}
		stack = append(stack, n)
		return true
	})
	return found, kind
}

// Exit names n when it is an exit, given stack, the nodes enclosing it inside
// the statement being checked: a return, goto or panic call, runtime.Goexit
// or a call that stops a test, or a break or continue whose target is not in
// stack.
func Exit(info *types.Info, n ast.Node, stack []ast.Node) (string, bool) {
	switch n := n.(type) {
	case *ast.ReturnStmt:
		return "return", true
	case *ast.CallExpr:
		// Goexit, and a test stop through it, run only the deferred calls. A
		// process exit (os.Exit, log.Fatal) runs none, so a defer would not help.
		if testident.Stops(info, n) || objident.PkgFunc(info, n, "runtime") == "Goexit" {
			return exprident.Print(n.Fun), true
		}
		return "panic", objident.Builtin(info, n, "panic")
	case *ast.BranchStmt:
		if n.Tok == token.GOTO {
			return "goto", true
		}
		// A fallthrough stays in its switch.
		if n.Tok == token.BREAK || n.Tok == token.CONTINUE {
			return n.Tok.String(), !targetInside(info, n, stack)
		}
	}
	return "", false
}

// targetInside reports whether the statement branch, a break or continue,
// leaves is one of stack's: its label's statement, or for an unlabeled
// branch any loop, and for an unlabeled break also any switch or select.
func targetInside(info *types.Info, branch *ast.BranchStmt, stack []ast.Node) bool {
	return slices.ContainsFunc(stack, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.LabeledStmt:
			return branch.Label != nil && info.Uses[branch.Label] == info.Defs[n.Label]
		case *ast.ForStmt, *ast.RangeStmt:
			return branch.Label == nil
		case *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			return branch.Label == nil && branch.Tok == token.BREAK
		}
		return false
	})
}

// Earlier yields, innermost first, for each statement list in stack that
// holds n, the statements before the one holding n.
func Earlier(n ast.Node, stack []ast.Node) iter.Seq[[]ast.Stmt] {
	return func(yield func([]ast.Stmt) bool) {
		child := n
		for _, parent := range slices.Backward(stack) {
			if list, ok := Body(parent); ok {
				i := slices.IndexFunc(list, func(s ast.Stmt) bool { return s == child })
				if !yield(list[:max(i, 0)]) {
					return
				}
			}
			child = parent
		}
	}
}

// EveryBranch reports whether stmt is an if/else chain ending in else, a
// switch or type switch with a default clause, or a select with a clause,
// and done holds for the statements of every branch. A select runs exactly
// one clause.
func EveryBranch(stmt ast.Stmt, done func([]ast.Stmt) bool) bool {
	switch s := stmt.(type) {
	case *ast.IfStmt:
		for done(s.Body.List) {
			switch e := s.Else.(type) {
			case *ast.IfStmt:
				s = e
			case *ast.BlockStmt:
				return done(e.List)
			default:
				return false
			}
		}
	case *ast.SwitchStmt:
		return everyClause(s.Body, done)
	case *ast.TypeSwitchStmt:
		return everyClause(s.Body, done)
	case *ast.SelectStmt:
		for _, c := range s.Body.List {
			if list, _ := Body(c); !done(list) {
				return false
			}
		}
		return len(s.Body.List) > 0
	}
	return false
}

// everyClause reports whether body, a switch body, has a default clause and
// done holds for the statements of every clause.
func everyClause(body *ast.BlockStmt, done func([]ast.Stmt) bool) bool {
	hasDefault := false
	for _, stmt := range body.List {
		clause, ok := stmt.(*ast.CaseClause)
		if !ok || !done(clause.Body) {
			return false
		}
		hasDefault = hasDefault || clause.List == nil
	}
	return hasDefault
}

// InLoop reports whether n's innermost enclosing loop, not crossing a
// function literal, is in the same function: a defer there runs only when
// the function returns, after every iteration.
func InLoop(file *ast.File, n ast.Node) bool {
	path, _ := astutil.PathEnclosingInterval(file, n.Pos(), n.End())
	for _, n := range path {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			return true
		case *ast.FuncLit, *ast.FuncDecl:
			return false
		}
	}
	return false
}
