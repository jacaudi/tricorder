package lockdefer

import (
	"fmt"
	"go/ast"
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
if/else chain ending in else, switch with default or select, labeled or
not, that does either in every branch. In a loop a deferred unlock runs at
function return, not at the end of the iteration, so the next Lock blocks:
it is a release only as a statement of the Lock's list after which every
path leaves every loop around the Lock in its function: a return, a call
that never returns (panic, runtime.Goexit, a test stop that always stops
such as t.Fatal or require.FailNow, or a process exit, os.Exit,
syscall.Exit or log.Fatal*, after which no iteration runs), a break of the
outermost loop or of a statement around it, a goto to a label after it, or
an if/else chain ending in else, switch with default or select that leaves
in every branch (a clause ending in fallthrough leaves when the next one
does) and that no break leaves. A continue, a break of an inner loop or of
that switch or select, a require assertion such as require.NoError (it
returns when it holds), a goto back into the loop, a fallthrough or the end
of the iteration after it, or one in every branch, holds the lock. The advice
there is a function or closure that defers the unlock. In a statement list holding the exit, the nearest earlier unlock or
re-Lock decides: an unlock releases the lock, and a re-Lock checked on its
own owns the exit. A re-Lock that restores a lock
taken outside its list (unlock before blocking, then Lock again: the list's
first unlock or Lock of the receiver is an unlock) is not checked on its own;
the outer lock owns the exits after it. A Lock after a deferred unlock of the
same receiver in its list is not checked: that defer releases it. A labeled
unlock counts, and a goto to a later label of the checked statements is not
an exit when the statements from the label release the lock; nor is a goto
back to a label after the Lock (a goto loop), whose statements the check
already scans. An unlock or
deferred unlock in a bare block { … } counts (a defer runs at function
return); one in an if, for or switch body counts only as a branch of such
an if/else chain, switch or select, never in a for body. Straight-line Lock…Unlock with no exit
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
// it with no exit before (stmtident.Held): an unlock, a deferred unlock, or an
// if/else chain, switch or select whose every branch does either.
func check(pass *analysis.Pass, file *ast.File, l lock, rest []ast.Stmt) {
	info := pass.TypesInfo
	x := exprident.Print(l.x)
	advice := fmt.Sprintf("call defer %s.%s() right after it (a deferred unlock runs when the function returns, not where the unlock is now, and also on panic)", x, l.unlock)
	loop := stmtident.Loop(file, l.call)
	if loop != nil {
		advice = fmt.Sprintf("move the locked section into a function or closure that calls defer %s.%s() (a defer directly in the loop would hold the lock until the function returns)", x, l.unlock)
	}
	// In a loop a deferred unlock runs at function return, not at the end of
	// the iteration, so the next Lock blocks: it is a release only where every
	// path after it leaves loop, the outermost loop around the Lock.
	leaving := l.leavingDefer(info, file, loop, rest)
	release := func(s ast.Stmt) bool {
		return l.unlocks(info, s) || l.defers(info, s) && (loop == nil || s == leaving)
	}
	owned := func(n ast.Node, stack []ast.Node) bool { return !l.unlockedBefore(info, n, stack) }
	exit, kind, held := stmtident.Held(info, rest, release, owned)
	switch {
	case exit != nil:
		pass.Reportf(l.call.Pos(), "%s.%s is still held at the %s on line %d; %s (Uber: defer to clean up)", x, l.name, kind, pass.Fset.Position(exit.Pos()).Line, advice)
	case held:
		pass.Reportf(l.call.Pos(), "%s.%s has no matching %s in this block; %s (Uber: defer to clean up)", x, l.name, l.unlock, advice)
	}
}

// leavingDefer returns, for a Lock in loop, the outermost loop around it,
// the first statement of rest, labels removed, that defers l's unlock, when
// every path after it leaves loop (stmtident.LeavesLoop), or nil.
func (l lock) leavingDefer(info *types.Info, file *ast.File, loop ast.Stmt, rest []ast.Stmt) ast.Stmt {
	if loop == nil {
		return nil
	}
	for j, s := range rest {
		if s := stmtident.Unlabel(s); l.defers(info, s) {
			if stmtident.LeavesLoop(info, file, loop, rest[j+1:]) {
				return s
			}
			return nil
		}
	}
	return nil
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
