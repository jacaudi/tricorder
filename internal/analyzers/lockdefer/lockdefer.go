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
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

// Analyzer reports a lock still held at an exit or past its statement list.
var Analyzer = &analysis.Analyzer{
	Name: "lockdefer",
	Doc: `reports a sync lock still held at an exit; defer the unlock

Lock / RLock of a sync.Mutex, sync.RWMutex or sync.Locker on an effect-free
receiver (a lock reached through a call is skipped), labeled or not, still
held on a path of its function's control-flow graph (golang.org/x/tools/go/cfg)
at a return, panic, runtime.Goexit or test-stopping call (t.Fatal,
t.FailNow, require.NoError: they call Goexit, which runs only deferred
calls), at a break, continue or goto that leaves the statements after the
Lock in its list, or at their end; a path that took a forward goto to a
label among them is reported at that goto. A call that never returns
(panic, runtime.Goexit, a test stop that always stops such as t.Fatal or
require.FailNow, or a process exit, os.Exit, syscall.Exit or log.Fatal*,
which runs no deferred call), also in parentheses, ends its path. An
unlock, labeled or not, releases the lock. A deferred unlock (defer
x.Unlock() or a deferred closure that calls it) covers every function exit
after it, but not a path that leaves the statements and can run the Lock
again (a for or range loop, a goto loop): it runs at function return, not
at the end of the iteration, so the next Lock blocks. The advice there,
when the Lock can run again from right after it, is a function or closure
that defers the unlock. A sure deferred unlock (defer x.Unlock(), or a
deferred function literal with a top-level x.Unlock() statement that only
statements that cannot leave the literal come before: no return, goto, call
that never returns or Lock of x in them, outside nested literals)
registered while one is pending (a for, range or goto loop that runs the defer again,
or a second defer after an unlock and a re-Lock: a pending deferred unlock
counts across a re-Lock only when the lock was released before it) is
reported: at return the second runs on a lock that is not held (for a
sync.Mutex, a run-time error); a deferred function literal that locks the
receiver again is no second one. Any other deferred closure is neither of
the two (it may skip its unlock or lock for itself first); a sure one
registered after it while the lock is held is the pending one. An
unlock while its deferred x.Unlock() call is pending, with no Lock again
and no deferred Lock registered after that call (it runs first; also a
deferred function literal that locks and does not unlock), reaching an exit
that runs deferred calls, also past the end of the statements after the
Lock in its list (a deferred call runs at return, whichever block
registered it), or a path that can run the Lock again before a Lock again,
is reported too: at return the deferred unlock runs on a lock that is not
held; so is a defer x.Unlock() registered while the lock is released. A
Lock again past the end of that list, held on a path back to the Lock, is
reported as held there: the Lock blocks. A re-Lock
that restores a lock taken outside its list (unlock before blocking, then
Lock again: the list's first unlock or Lock of the receiver is an unlock) is
not checked on its own and holds the outer lock again; any other re-Lock of
the receiver is checked on its own and owns what follows. A Lock after a
deferred unlock of the same receiver in its list (defer x.Unlock() or a
deferred closure that calls it), with no Lock of it before there, gets the
full check with that defer pending from the start: it covers the exits
after the Lock, but not a path back to it, and a second sure one is
deferred twice. A lock is reported as held for good when a path reaches a point
from which no path releases it, defers its unlock or ends the process
(select {}, an endless loop), also when another path releases it: that path
never returns, so a deferred unlock would not run there either; a path that
ends the process does not hold it for good. Straight-line Lock…Unlock with
no exit between is not reported (D180). Known false positives (design §7.1):
a lock handed to another function to release, such as a delegating func (w
*wrap) Lock() { w.mu.Lock() }, a helper that returns the locked value, or a
goroutine that unlocks it while this path parks (go func() { mu.Unlock()
}(); select {}); a lock another function takes back after an unlock under
its deferred unlock (defer s.relock(), or s.relock() before the return),
or a TryLock loop that takes it back (for !mu.TryLock() { wait() });
suppress with //nolint:tricorder // lockdefer: <why>

(Uber: defer to clean up)`,
	URL: rulesurl.TR("lockdefer"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	graphs := stmtident.NewGraphs(info)
	for _, f := range scope.Files(pass, true) {
		// restoring holds every lock statement of f, labels removed, and
		// whether it restores a lock taken outside its list.
		restoring := map[ast.Node]bool{}
		var checked []func()
		stmtident.Lists(f, func(list []ast.Stmt) {
			for i, stmt := range list {
				l, ok := lockStmt(info, stmt)
				if !ok {
					continue
				}
				restoring[stmtident.Unlabel(stmt)] = l.restores(info, list[:i])
				var owned bool
				l.pending, owned = l.deferredBefore(info, list[:i])
				if !restoring[stmtident.Unlabel(stmt)] && !owned {
					checked = append(checked, func() { check(pass, graphs.Of(f, stmt), l, list[i+1:], restoring) })
				}
			}
		})
		for _, c := range checked {
			c()
		}
	}
	return nil, nil
}

// lock is a lock statement x.Lock() or x.RLock().
type lock struct {
	stmt   *ast.ExprStmt // the statement, labels removed
	call   *ast.CallExpr
	x      ast.Expr // the receiver, effect-free
	name   string   // Lock or RLock
	unlock string   // Unlock or RUnlock
	mutex  bool     // a sync.Mutex's Lock
	// pending is an unlock deferred before the Lock in its list, or nil.
	pending ast.Stmt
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
	l, ok := lockCall(info, es.X)
	l.stmt = es
	return l, ok
}

// lockCall returns the lock e takes when e is such a call, its stmt nil.
func lockCall(info *types.Info, e ast.Expr) (lock, bool) {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return lock{}, false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	fn, isFunc := typeutil.Callee(info, call).(*types.Func)
	if !ok || !isFunc || fn.Name() != "Lock" && fn.Name() != "RLock" || !exprident.Pure(info, sel.X) {
		return lock{}, false // the name test first: FullName allocates
	}
	switch fn.FullName() {
	case "(*sync.Mutex).Lock", "(*sync.RWMutex).Lock", "(sync.Locker).Lock":
		return lock{nil, call, sel.X, fn.Name(), "Unlock", fn.FullName() == "(*sync.Mutex).Lock", nil}, true
	case "(*sync.RWMutex).RLock":
		return lock{nil, call, sel.X, fn.Name(), "RUnlock", false, nil}, true
	}
	return lock{}, false
}

// check reports l when the statements after it, rest, leave it held at an
// exit or at their end on a path of g, its function's graph
// (stmtident.Graph.Held), or else defer its unlock twice, or else unlock it
// while its deferred unlock is pending (Verdict.Released); l.pending is
// pending from the start.
func check(pass *analysis.Pass, g *stmtident.Graph, l lock, rest []ast.Stmt, restoring map[ast.Node]bool) {
	var twice [2]ast.Node // a deferred unlock registered while that one was pending
	v := g.Held(stmtident.Region{Taken: l.stmt, Rest: rest, Start: []stmtident.Fact{{Open: true, Deferred: l.pending}}, Transfer: l.transfer(pass.TypesInfo, restoring, &twice)})
	x := exprident.Print(l.x)
	line := func(n ast.Node) int { return pass.Fset.Position(n.Pos()).Line }
	advice := fmt.Sprintf("call defer %s.%s() right after it (a deferred unlock runs when the function returns, not where the unlock is now, and also on panic)", x, l.unlock)
	if v.Loop {
		advice = fmt.Sprintf("move the locked section into a function or closure that calls defer %s.%s() (a defer directly in the loop would hold the lock until the function returns)", x, l.unlock)
	}
	switch {
	case v.Parked:
		pass.Reportf(l.call.Pos(), "%s.%s is held for good on a path that never returns (an endless loop or select {}); call %s.%s() before that path loops or parks (a deferred unlock runs only when the function returns) (Uber: defer to clean up)", x, l.name, x, l.unlock)
	case v.Held && v.Pos != token.NoPos:
		pass.Reportf(l.call.Pos(), "%s.%s is still held at the %s on line %d; %s (Uber: defer to clean up)", x, l.name, v.Kind, pass.Fset.Position(v.Pos).Line, advice)
	case v.Held:
		pass.Reportf(l.call.Pos(), "%s.%s has no matching %s in this block; %s (Uber: defer to clean up)", x, l.name, l.unlock, advice)
	case twice[1] != nil:
		l.reportTwice(pass, rest, twice, line)
	case v.Released.Released != nil && v.Released.Released == v.Released.Deferred:
		pass.Reportf(l.call.Pos(), "%s.%s is unlocked before its %s is deferred on line %d; at return the deferred %s runs on %s", x, l.name, l.unlock, line(v.Released.Deferred), l.unlock, l.unheld())
	case v.Released.Released != nil:
		pass.Reportf(l.call.Pos(), "%s.%s is unlocked on line %d while the %s deferred on line %d is still pending; at return the deferred %s runs on %s", x, l.name, line(v.Released.Released), l.unlock, line(v.Released.Deferred), l.unlock, l.unheld())
	}
}

// unheld is what a deferred unlock runs on once l is released.
func (l lock) unheld() string {
	switch {
	case l.mutex:
		return `an unlocked mutex (sync.Mutex.Unlock: "It is a run-time error if m is not locked on entry to Unlock")`
	case l.unlock == "RUnlock":
		return `a lock that is not held (sync.RWMutex.RUnlock: "It is a run-time error if rw is not locked for reading on entry to RUnlock")`
	}
	return "a lock that is not held"
}

// reportTwice reports l's unlock deferred twice: by the defers twice holds,
// or, when that is one defer run again, in its loop or after the goto back
// to it (a jump to before l leaves the checked statements, so one of the two
// runs it again).
func (l lock) reportTwice(pass *analysis.Pass, rest []ast.Stmt, twice [2]ast.Node, line func(ast.Node) int) {
	atReturn := "at return the second runs on " + l.unheld()
	x := exprident.Print(l.x)
	if twice[0] == twice[1] {
		how := "in its loop"
		if back := gotoBack(pass.TypesInfo, rest, twice[1]); back != nil {
			how = fmt.Sprintf("after the goto on line %d", line(back))
		}
		pass.Reportf(l.call.Pos(), "%s.%s has its %s deferred twice: the defer on line %d runs again %s; %s", x, l.name, l.unlock, line(twice[1]), how, atReturn)
		return
	}
	pass.Reportf(l.call.Pos(), "%s.%s has its %s deferred twice (lines %d and %d): %s", x, l.name, l.unlock, line(twice[0]), line(twice[1]), atReturn)
}

// gotoBack returns the first goto in rest, outside function literals, after
// d that jumps to a label in rest at or before d, or nil.
func gotoBack(info *types.Info, rest []ast.Stmt, d ast.Node) *ast.BranchStmt {
	var back *ast.BranchStmt
	for _, s := range rest {
		ast.Inspect(s, func(n ast.Node) bool {
			if _, lit := n.(*ast.FuncLit); lit || back != nil {
				return false
			}
			if b, ok := n.(*ast.BranchStmt); ok && b.Tok == token.GOTO && b.Pos() > d.Pos() {
				if label := info.Uses[b.Label]; label != nil && rest[0].Pos() <= label.Pos() && label.Pos() <= d.Pos() {
					back = b
				}
			}
			return true
		})
	}
	return back
}

// transfer is l's step through a node: an unlock releases it (Released when
// a deferred x.Unlock() is pending, until l is taken again; Retake when a
// deferred Lock after it runs first), a deferred unlock covers the exits
// after it but not a path back to the Lock (while l is held, a sure one is
// the pending one over a deferred literal that is not; a sure one
// registered while another is pending is recorded in twice, but not a
// deferred literal that locks l again), and a re-Lock that restores l
// (restoring) takes it again. One that does not is checked on its own and
// owns what follows: l's path ends there, unless l was released before it
// with its deferred unlock still pending: it takes l again under that
// unlock, which counts on into twice (two read locks, each with a deferred RUnlock,
// balance).
func (l lock) transfer(info *types.Info, restoring map[ast.Node]bool, twice *[2]ast.Node) stmtident.Transfer {
	return func(n ast.Node, f stmtident.Fact) (stmtident.Fact, bool) {
		s, _ := n.(ast.Stmt)
		switch {
		case s == nil:
		case l.defersRelock(info, s, f):
			f.Released, f.Retake = nil, true
		case l.unlocks(info, s):
			if l.overdraws(info, f) {
				f.Released = s
			}
			f.Open = false
		case l.pends(info, s, f):
			f.Deferred, f.Retake, f.Released = s, false, l.late(info, s, f) // a deferred Lock before s runs after it
		case l.sure(info, s) && !l.relockingDefer(info, s):
			if twice[1] == nil || s.Pos() < twice[1].Pos() {
				*twice = [2]ast.Node{f.Deferred, s}
			}
		case l.relocks(info, s):
			if !restoring[s] && (f.Deferred == nil || f.Open) {
				return f, false // that Lock is checked on its own and owns what follows
			}
			f.Open, f.Released = true, nil
		}
		return f, true
	}
}

// defersRelock reports whether stmt defers l's Lock, or a function literal
// that locks l and does not unlock it, while f has a deferred unlock
// pending: it runs before that unlock (last in, first out) and takes l back,
// also from an unlock after it.
func (l lock) defersRelock(info *types.Info, stmt ast.Stmt, f stmtident.Fact) bool {
	d, ok := stmt.(*ast.DeferStmt)
	return ok && f.Deferred != nil && (l.relocksCall(info, d.Call) || l.relockingDefer(info, stmt) && !l.defers(info, stmt))
}

// pends reports whether stmt defers l's unlock and becomes f's pending one:
// the first, or, while l is held, a sure one after a deferred literal that
// is not, which may skip its unlock or lock for itself first. One registered
// while l is released takes nothing over: it is deferred twice.
func (l lock) pends(info *types.Info, stmt ast.Stmt, f stmtident.Fact) bool {
	return l.defers(info, stmt) && (f.Deferred == nil || f.Open && l.sure(info, stmt) && !l.sure(info, f.Deferred))
}

// late returns stmt when it is defer x.Unlock() registered while l is
// released, the first deferred unlock of f's path: at return it runs on a
// lock not held, unless l is taken again first. Else nil: f's Released is
// nil whenever pends holds.
func (l lock) late(info *types.Info, stmt ast.Stmt, f stmtident.Fact) ast.Node {
	if !f.Open && l.direct(info, stmt) {
		return stmt
	}
	return nil
}

// sure reports whether n defers l's unlock so that it runs whenever the
// deferred call does: defer x.Unlock(), or a deferred function literal with
// a top-level x.Unlock() statement that only statements that cannot leave
// the literal come before (stops): a block's statements run in sequence.
//
// shortcut: a call that never returns ends the walk only as an expression
// statement, and a statement that never ends without leaving (select {}, an
// endless for) does not end it; treat them as leaving if a false report
// shows one.
func (l lock) sure(info *types.Info, n ast.Node) bool {
	if l.direct(info, n) {
		return true
	}
	d, ok := n.(*ast.DeferStmt)
	if !ok {
		return false
	}
	lit, ok := ast.Unparen(d.Call.Fun).(*ast.FuncLit)
	if !ok {
		return false
	}
	for _, s := range lit.Body.List {
		if l.unlocks(info, s) {
			return true
		}
		if l.stops(info, s) {
			return false
		}
	}
	return false
}

// stops reports whether s, a top-level statement of a deferred literal, can
// leave it before the next one (a return, a goto, or a call that never
// returns, stmtident.Never: panic, runtime.Goexit, os.Exit, log.Fatal*), or
// locks l (the literal then locks for itself first), outside function
// literals. A break or continue in s ends s or a statement in it: its label
// names an enclosing statement and is not seen in a nested function (Go
// spec, Break statements, Continue statements, Label scopes).
func (l lock) stops(info *types.Info, s ast.Stmt) bool {
	found := false
	ast.Inspect(s, func(n ast.Node) bool {
		if found {
			return false // Inspect visits the siblings of a node it stopped at
		}
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			found = true
		case *ast.BranchStmt:
			found = n.Tok == token.GOTO
		case *ast.ExprStmt:
			call, ok := ast.Unparen(n.X).(*ast.CallExpr)
			found = l.relocks(info, n) || ok && stmtident.Never(info, call)
		}
		return !found
	})
	return found
}

// overdraws reports whether an unlock now leaves f's pending deferred unlock
// to run on a lock not held: it is defer x.Unlock() itself, whose receiver
// is fixed at the defer statement and which always runs (a deferred function
// literal may skip its unlock, lock for itself first, or read a receiver
// assigned since); no deferred Lock registered after it runs first; and no
// earlier unlock on the path, the one that released the lock, is named yet.
func (l lock) overdraws(info *types.Info, f stmtident.Fact) bool {
	return l.direct(info, f.Deferred) && !f.Retake && f.Released == nil
}

// direct reports whether n is defer x.Unlock() itself.
func (l lock) direct(info *types.Info, n ast.Node) bool {
	d, ok := n.(*ast.DeferStmt)
	return ok && l.isUnlock(info, d.Call)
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

// relockingDefer reports whether stmt defers a function literal that also
// takes l again (unlock, wait, Lock): it leaves the lock held for a
// deferred unlock registered before it, so it is no second one.
func (l lock) relockingDefer(info *types.Info, stmt ast.Stmt) bool {
	d, _ := stmt.(*ast.DeferStmt)
	lit, ok := ast.Unparen(d.Call.Fun).(*ast.FuncLit)
	if !ok {
		return false
	}
	found := false
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if s, ok := n.(ast.Stmt); ok && l.relocks(info, s) {
			found = true
		}
		_, isLit := n.(*ast.FuncLit)
		return !found && !isLit
	})
	return found
}

// relocks reports whether stmt is a lock statement taking l again, labeled
// or not.
func (l lock) relocks(info *types.Info, stmt ast.Stmt) bool {
	es, ok := stmtident.Unlabel(stmt).(*ast.ExprStmt)
	return ok && l.relocksCall(info, es.X)
}

// relocksCall reports whether e calls a lock method taking l again: the same
// receiver, released by the same unlock method.
func (l lock) relocksCall(info *types.Info, e ast.Expr) bool {
	m, ok := lockCall(info, e)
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

// deferredBefore returns the first statement before l in its list that
// defers its unlock, or nil: that defer releases l at return, and a second
// one would unlock twice. owned reports a Lock of l before l in the list
// too: that Lock's check carries the pending unlock over l.
func (l lock) deferredBefore(info *types.Info, before []ast.Stmt) (pending ast.Stmt, owned bool) {
	i := slices.IndexFunc(before, func(s ast.Stmt) bool { return l.defers(info, s) })
	if i < 0 {
		return nil, false
	}
	return before[i], slices.ContainsFunc(before, func(s ast.Stmt) bool { return l.relocks(info, s) })
}
