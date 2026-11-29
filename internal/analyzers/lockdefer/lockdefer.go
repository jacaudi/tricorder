package lockdefer

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
	"github.com/jacaudi/tricorder/internal/testident"
)

// Analyzer reports a lock still held at an exit or past its statement list.
var Analyzer = &analysis.Analyzer{
	Name: "lockdefer",
	Doc: `reports a sync lock still held at an exit; defer the unlock

Lock / RLock of a sync.Mutex, sync.RWMutex or sync.Locker on an effect-free
receiver (a lock reached through a call is skipped), labeled or not, still
held at a return, goto, panic, runtime.Goexit, test-stopping call (t.Fatal,
t.FailNow, require.NoError: they call Goexit, which runs only deferred calls)
or a break / continue that leaves the checked statements (os.Exit and
log.Fatal are not exits: no deferred call runs), or past the end of its
statement list with no later unlock,
deferred unlock (defer x.Unlock() or a deferred closure that calls it),
if/else chain ending in else, switch with default or select that unlocks in
every branch; in a loop the advice is a function or closure that defers the
unlock. In a statement list holding the exit, the nearest earlier unlock or
re-Lock decides: an unlock releases the lock, and a re-Lock checked on its
own owns the exit. A re-Lock that restores a lock
taken outside its list (unlock before blocking, then Lock again: the list's
first unlock or Lock of the receiver is an unlock) is not checked on its own;
the outer lock owns the exits after it. A Lock after a deferred unlock of the
same receiver in its list is not checked: that defer releases it. Straight-line Lock…Unlock with no exit
between is not reported (D180). Known false positive (design §7.1): a lock handed to
another function to release, such as a delegating func (w *wrap) Lock() {
w.mu.Lock() } or a helper that returns the locked value; suppress with
//nolint:tricorder // lockdefer: <why>

(Uber: defer to clean up)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-lockdefer",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		stmtident.Lists(f, func(list []ast.Stmt) {
			for i, stmt := range list {
				if l, ok := lockStmt(pass.TypesInfo, stmt); ok && !l.restores(pass.TypesInfo, list[:i]) && !l.deferredBefore(pass.TypesInfo, list[:i]) {
					check(pass, f, l, list[i+1:])
				}
			}
		})
	}
	return nil, nil
}

// lock is a lock statement x.Lock() or x.RLock().
type lock struct {
	call   *ast.CallExpr
	x      ast.Expr // the receiver, effect-free
	name   string   // Lock or RLock
	unlock string   // Unlock or RUnlock
}

// lockStmt returns the lock stmt takes when stmt is an expression statement
// calling (*sync.Mutex).Lock, (*sync.RWMutex).Lock or RLock, or
// sync.Locker.Lock on an effect-free receiver, labeled or not. A lock reached
// through a call is skipped: its unlock can't be matched.
func lockStmt(info *types.Info, stmt ast.Stmt) (lock, bool) {
	if ls, ok := stmt.(*ast.LabeledStmt); ok {
		return lockStmt(info, ls.Stmt)
	}
	es, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return lock{}, false
	}
	call, ok := ast.Unparen(es.X).(*ast.CallExpr)
	if !ok {
		return lock{}, false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	fn, isFunc := typeutil.Callee(info, call).(*types.Func)
	if !ok || !isFunc || !exprident.Pure(info, sel.X) {
		return lock{}, false
	}
	switch fn.FullName() {
	case "(*sync.Mutex).Lock", "(*sync.RWMutex).Lock", "(sync.Locker).Lock":
		return lock{call, sel.X, fn.Name(), "Unlock"}, true
	case "(*sync.RWMutex).RLock":
		return lock{call, sel.X, fn.Name(), "RUnlock"}, true
	}
	return lock{}, false
}

// check reports l unless rest, the statements after it in its list, releases
// it with no exit before: an unlock, a deferred unlock, or an if/else chain
// or switch whose every branch unlocks.
func check(pass *analysis.Pass, file *ast.File, l lock, rest []ast.Stmt) {
	info := pass.TypesInfo
	x := exprident.Print(l.x)
	advice := fmt.Sprintf("call defer %s.%s() right after it (a deferred unlock runs when the function returns, not where the unlock is now, and also on panic)", x, l.unlock)
	if inLoop(file, l.call) {
		advice = fmt.Sprintf("move the locked section into a function or closure that calls defer %s.%s() (a defer directly in the loop would hold the lock until the function returns)", x, l.unlock)
	}
	for _, stmt := range rest {
		if l.unlocks(info, stmt) || l.defers(info, stmt) {
			return
		}
		if exit, kind := l.exit(info, stmt); exit != nil {
			pass.Reportf(l.call.Pos(), "%s.%s is still held at the %s on line %d; %s (Uber: defer to clean up)", x, l.name, kind, pass.Fset.Position(exit.Pos()).Line, advice)
			return
		}
		if l.releases(info, stmt) {
			return
		}
	}
	pass.Reportf(l.call.Pos(), "%s.%s has no matching %s in this block; %s (Uber: defer to clean up)", x, l.name, l.unlock, advice)
}

// inLoop reports whether call's innermost enclosing loop, not crossing a
// function literal, is in the same function: a defer there would hold every
// iteration's lock until the function returns.
func inLoop(file *ast.File, call *ast.CallExpr) bool {
	path, _ := astutil.PathEnclosingInterval(file, call.Pos(), call.End())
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

// unlocks reports whether stmt is the expression statement x.Unlock(), or
// x.RUnlock() for an RLock.
func (l lock) unlocks(info *types.Info, stmt ast.Stmt) bool {
	es, ok := stmt.(*ast.ExprStmt)
	return ok && l.isUnlock(info, es.X)
}

// defers reports whether stmt is defer x.Unlock(), or defer of a function
// literal whose body calls it.
func (l lock) defers(info *types.Info, stmt ast.Stmt) bool {
	d, ok := stmt.(*ast.DeferStmt)
	if !ok {
		return false
	}
	if l.isUnlock(info, d.Call) {
		return true
	}
	lit, ok := ast.Unparen(d.Call.Fun).(*ast.FuncLit)
	if !ok {
		return false
	}
	found := false
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && l.isUnlock(info, e) {
			found = true
		}
		_, isLit := n.(*ast.FuncLit)
		return !found && !isLit
	})
	return found
}

// isUnlock reports whether e calls l's unlock method on a receiver that is
// the same expression as the lock's.
func (l lock) isUnlock(info *types.Info, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	fn, isFunc := typeutil.Callee(info, call).(*types.Func)
	return ok && isFunc && fn.Name() == l.unlock && exprident.Same(info, sel.X, l.x)
}

// relocks reports whether stmt is a lock statement taking l again: the same
// receiver, released by the same unlock method.
func (l lock) relocks(info *types.Info, stmt ast.Stmt) bool {
	m, ok := lockStmt(info, stmt)
	return ok && m.unlock == l.unlock && exprident.Same(info, m.x, l.x)
}

// restores reports whether l, after the statements before in its list,
// restores a lock taken outside the list: the first of them that unlocks or
// locks its receiver is an unlock (unlock before blocking, then lock again).
// The outer lock owns what follows, so l is not checked on its own.
func (l lock) restores(info *types.Info, before []ast.Stmt) bool {
	for _, s := range before {
		if l.unlocks(info, s) {
			return true
		}
		if l.relocks(info, s) {
			return false
		}
	}
	return false
}

// deferredBefore reports whether a statement before l in its list defers its
// unlock: that defer releases l at return, and a second one would unlock twice.
func (l lock) deferredBefore(info *types.Info, before []ast.Stmt) bool {
	return slices.ContainsFunc(before, func(s ast.Stmt) bool { return l.defers(info, s) })
}

// releases reports whether stmt is an if/else chain ending in else, a switch
// or type switch with a default clause, or a select with a clause, every
// branch of which has the unlock as a top-level statement. A select runs
// exactly one clause.
func (l lock) releases(info *types.Info, stmt ast.Stmt) bool {
	unlocked := func(list []ast.Stmt) bool {
		return slices.ContainsFunc(list, func(s ast.Stmt) bool { return l.unlocks(info, s) })
	}
	switch s := stmt.(type) {
	case *ast.IfStmt:
		for unlocked(s.Body.List) {
			switch e := s.Else.(type) {
			case *ast.IfStmt:
				s = e
			case *ast.BlockStmt:
				return unlocked(e.List)
			default:
				return false
			}
		}
	case *ast.SwitchStmt:
		return everyClause(s.Body, unlocked)
	case *ast.TypeSwitchStmt:
		return everyClause(s.Body, unlocked)
	case *ast.SelectStmt:
		for _, c := range s.Body.List {
			if list, _ := stmtident.Body(c); !unlocked(list) {
				return false
			}
		}
		return len(s.Body.List) > 0
	}
	return false
}

// everyClause reports whether body, a switch body, has a default clause and
// unlocked holds for the statements of every clause.
func everyClause(body *ast.BlockStmt, unlocked func([]ast.Stmt) bool) bool {
	hasDefault := false
	for _, stmt := range body.List {
		clause, ok := stmt.(*ast.CaseClause)
		if !ok || !unlocked(clause.Body) {
			return false
		}
		hasDefault = hasDefault || clause.List == nil
	}
	return hasDefault
}

// exit returns the first exit in stmt, in source order, and its kind: a
// return, goto or panic call, or a break or continue whose target is not
// inside stmt, nested anywhere but in a function literal, that no unlock
// precedes in a statement list holding it.
func (l lock) exit(info *types.Info, stmt ast.Stmt) (ast.Node, string) {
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
		if k, ok := exitKind(info, n, stack); ok && !l.unlockedBefore(info, n, stack) {
			found, kind = n, k
			return false
		}
		stack = append(stack, n)
		return true
	})
	return found, kind
}

// exitKind names n when it is an exit, given the nodes enclosing it inside
// the statement being checked.
func exitKind(info *types.Info, n ast.Node, stack []ast.Node) (string, bool) {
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

// unlockedBefore reports whether l does not own the exit n: in the innermost
// statement list holding n (inside the checked statement; stack never enters
// a function literal) that has an earlier unlock or re-lock of l, the nearest
// one decides. An unlock releases the lock on every path to n, which narrows
// design §7.1's "its own innermost statement list" (plan-level ruling 3): the
// inner return in if err != nil { mu.Unlock(); if x { return a }; return b }
// holds no lock. A re-lock checked on its own owns n; one that restores l
// (restores) leaves l holding the lock, so l owns n.
func (l lock) unlockedBefore(info *types.Info, n ast.Node, stack []ast.Node) bool {
	child := n
	for _, parent := range slices.Backward(stack) {
		if list, ok := stmtident.Body(parent); ok {
			i := slices.IndexFunc(list, func(s ast.Stmt) bool { return s == child })
			for j, s := range slices.Backward(list[:max(i, 0)]) {
				if l.unlocks(info, s) {
					return true
				}
				if l.relocks(info, s) {
					return !l.restores(info, list[:j])
				}
			}
		}
		child = parent
	}
	return false
}
