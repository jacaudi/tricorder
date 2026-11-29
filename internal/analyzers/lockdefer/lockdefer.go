package lockdefer

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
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
same receiver in its list is not checked: that defer releases it. A labeled
unlock counts, and a goto to a later label of the checked statements is not
an exit when the statements from the label release the lock. An unlock or
deferred unlock in a bare block { … } counts (a defer runs at function
return); one in an if, for or switch body does not. Straight-line Lock…Unlock with no exit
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
	if stmtident.InLoop(file, l.call) {
		advice = fmt.Sprintf("move the locked section into a function or closure that calls defer %s.%s() (a defer directly in the loop would hold the lock until the function returns)", x, l.unlock)
	}
	exit, kind, held := l.held(info, rest)
	switch {
	case exit != nil:
		pass.Reportf(l.call.Pos(), "%s.%s is still held at the %s on line %d; %s (Uber: defer to clean up)", x, l.name, kind, pass.Fset.Position(exit.Pos()).Line, advice)
	case held:
		pass.Reportf(l.call.Pos(), "%s.%s has no matching %s in this block; %s (Uber: defer to clean up)", x, l.name, l.unlock, advice)
	}
}

// held returns the first exit in rest at which l is still held, and whether
// l is still held there or, with no exit, at rest's end. A bare block always
// runs, so its statements are scanned in place: a defer in it runs at
// function return like any other.
func (l lock) held(info *types.Info, rest []ast.Stmt) (ast.Node, string, bool) {
	for i, stmt := range rest {
		if l.unlocks(info, stmt) || l.defers(info, stmt) {
			return nil, "", false
		}
		if b, ok := stmt.(*ast.BlockStmt); ok {
			if exit, kind, held := l.held(info, b.List); exit != nil || !held {
				return exit, kind, held
			}
			continue
		}
		if exit, kind := l.exit(info, stmt, rest[i+1:]); exit != nil {
			return exit, kind, true
		}
		if l.releases(info, stmt) {
			return nil, "", false
		}
	}
	return nil, "", true
}

// unlocks reports whether stmt is the expression statement x.Unlock(), or
// x.RUnlock() for an RLock, labeled or not.
func (l lock) unlocks(info *types.Info, stmt ast.Stmt) bool {
	if ls, ok := stmt.(*ast.LabeledStmt); ok {
		return l.unlocks(info, ls.Stmt)
	}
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

// releases reports whether stmt is an if/else chain, switch or select every
// branch of which has the unlock as a top-level statement
// (stmtident.EveryBranch).
func (l lock) releases(info *types.Info, stmt ast.Stmt) bool {
	return stmtident.EveryBranch(stmt, func(list []ast.Stmt) bool {
		return slices.ContainsFunc(list, func(s ast.Stmt) bool { return l.unlocks(info, s) })
	})
}

// exit returns the first exit in stmt (stmtident.FirstExit) that no unlock
// precedes in a statement list holding it, other than a goto to a label of
// later, the statements after stmt, from which l is released.
func (l lock) exit(info *types.Info, stmt ast.Stmt, later []ast.Stmt) (ast.Node, string) {
	return stmtident.FirstExit(info, stmt, func(n ast.Node, stack []ast.Node) bool {
		return !l.unlockedBefore(info, n, stack) && !l.releasedAt(info, n, later)
	})
}

// releasedAt reports whether n is a goto to the label of a statement of later
// from which l is released: the jump stays in the checked statements.
func (l lock) releasedAt(info *types.Info, n ast.Node, later []ast.Stmt) bool {
	b, ok := n.(*ast.BranchStmt)
	if !ok || b.Tok != token.GOTO {
		return false
	}
	k := slices.IndexFunc(later, func(s ast.Stmt) bool {
		for ls, ok := s.(*ast.LabeledStmt); ok; ls, ok = ls.Stmt.(*ast.LabeledStmt) {
			if info.Defs[ls.Label] == info.Uses[b.Label] {
				return true
			}
		}
		return false
	})
	if k < 0 {
		return false
	}
	_, _, held := l.held(info, later[k:])
	return !held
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
	for before := range stmtident.Earlier(n, stack) {
		for j, s := range slices.Backward(before) {
			if l.unlocks(info, s) {
				return true
			}
			if l.relocks(info, s) {
				return !l.restores(info, before[:j])
			}
		}
	}
	return false
}
