package stmtident

import (
	"go/ast"
	"go/token"
	"go/types"
	"iter"
	"slices"

	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/testident"
	"github.com/jacaudi/tricorder/internal/typeident"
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

// Held returns the first exit in rest, the statements after a resource is
// taken, at which it is still held, and whether it is held there or, with no
// exit, at rest's end. release reports whether a statement, its labels
// removed, releases it; owned reports whether an exit n (FirstExit) holds
// it. A statement releases it when release holds for it or, as an if/else
// chain, switch or select, for a statement of every branch (EveryBranch). A
// bare block always runs, so its statements are scanned in place: a defer in
// it runs at function return like any other. A goto to the label of a
// statement of rest, or of a list around a bare block holding the goto, is
// not an exit when it jumps back (a goto loop: the scan covers the statements
// from the label on) or ahead to statements from which the resource is
// released.
func Held(info *types.Info, rest []ast.Stmt, release func(ast.Stmt) bool, owned func(n ast.Node, stack []ast.Node) bool) (ast.Node, string, bool) {
	s := scan{info: info, release: release, owned: owned, from: map[ast.Stmt]bool{}}
	return s.held(rest, nil)
}

// enclosing is a statement list the scan is in and the index of the
// statement being scanned: the bare block, or the statement, holding a goto.
type enclosing struct {
	list []ast.Stmt
	at   int
}

// scan is one Held call: its predicates, and whether the resource is still
// held after the statements from each label a goto reaches. That depends
// only on those statements, so each is scanned once: re-scanning them per
// goto takes time exponential in a chain of forward gotos.
type scan struct {
	info    *types.Info
	release func(ast.Stmt) bool
	owned   func(n ast.Node, stack []ast.Node) bool
	from    map[ast.Stmt]bool // keyed by the first statement of the suffix
}

// held scans rest, a statement list inside the bare blocks of outer.
func (s scan) held(rest []ast.Stmt, outer []enclosing) (ast.Node, string, bool) {
	released := func(stmt ast.Stmt) bool { return s.release(Unlabel(stmt)) }
	for i, stmt := range rest {
		if released(stmt) {
			return nil, "", false
		}
		lists := append(slices.Clip(outer), enclosing{rest, i})
		if b, ok := Unlabel(stmt).(*ast.BlockStmt); ok {
			if exit, kind, held := s.held(b.List, lists); exit != nil || !held {
				return exit, kind, held
			}
			continue
		}
		exit, kind := FirstExit(s.info, stmt, func(n ast.Node, stack []ast.Node) bool {
			for j, e := range slices.Backward(lists) {
				if k := gotoTarget(s.info, n, e.list); k >= 0 {
					return k > e.at && s.heldFrom(e.list[k:], lists[:j]) && s.owned(n, stack)
				}
			}
			return s.owned(n, stack)
		})
		if exit != nil {
			return exit, kind, true
		}
		if EveryBranch(stmt, func(list []ast.Stmt) bool { return slices.ContainsFunc(list, released) }) {
			return nil, "", false
		}
	}
	return nil, "", true
}

// heldFrom reports whether the resource is still held after rest, the
// statements from a goto's label inside the bare blocks of outer, and after
// those blocks, scanning them once per Held call.
func (s scan) heldFrom(rest []ast.Stmt, outer []enclosing) bool {
	held, ok := s.from[rest[0]]
	if !ok {
		var exit ast.Node
		exit, _, held = s.held(rest, outer)
		// At a bare block's end the scan goes on after the block.
		for n := len(outer) - 1; exit == nil && held && n >= 0; n-- {
			if after := outer[n].list[outer[n].at+1:]; len(after) > 0 {
				held = s.heldFrom(after, outer[:n])
				break
			}
		}
		s.from[rest[0]] = held
	}
	return held
}

// gotoTarget returns the index of the statement of rest whose label n, a
// goto, jumps to, or -1 when n is not such a goto.
func gotoTarget(info *types.Info, n ast.Node, rest []ast.Stmt) int {
	b, ok := n.(*ast.BranchStmt)
	if !ok || b.Tok != token.GOTO {
		return -1
	}
	return slices.IndexFunc(rest, func(s ast.Stmt) bool {
		for ls, ok := s.(*ast.LabeledStmt); ok; ls, ok = ls.Stmt.(*ast.LabeledStmt) {
			if info.Defs[ls.Label] == info.Uses[b.Label] {
				return true
			}
		}
		return false
	})
}

// Unlabel returns stmt without its labels.
func Unlabel(stmt ast.Stmt) ast.Stmt {
	for {
		ls, ok := stmt.(*ast.LabeledStmt)
		if !ok {
			return stmt
		}
		stmt = ls.Stmt
	}
}

// EveryBranch reports whether stmt, its labels removed, is an if/else chain
// ending in else, a switch or type switch with a default clause, or a select
// with a clause, and done holds for the statements of every branch. A select
// runs exactly one clause.
func EveryBranch(stmt ast.Stmt, done func([]ast.Stmt) bool) bool {
	switch s := Unlabel(stmt).(type) {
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

// Loop returns n's outermost enclosing for or range statement in the same
// function, not crossing a function literal, or nil.
func Loop(file *ast.File, n ast.Node) ast.Stmt {
	var loop ast.Stmt
	path, _ := astutil.PathEnclosingInterval(file, n.Pos(), n.End())
	for _, n := range path {
		switch n := n.(type) {
		case *ast.ForStmt:
			loop = n
		case *ast.RangeStmt:
			loop = n
		case *ast.FuncLit, *ast.FuncDecl:
			return loop
		}
	}
	return loop
}

// GotoLoop returns Loop widened to every goto loop around n in its function:
// when a goto after n jumps back to a label at or before n, a block ending at
// the last such goto or at the end of that for or range, whichever is later.
func GotoLoop(info *types.Info, file *ast.File, n ast.Node) ast.Stmt {
	path, _ := astutil.PathEnclosingInterval(file, n.Pos(), n.End())
	for _, p := range path {
		switch p := p.(type) {
		case *ast.FuncLit:
			return gotoLoop(info, p.Body, n, Loop(file, n))
		case *ast.FuncDecl:
			return gotoLoop(info, p.Body, n, Loop(file, n))
		}
	}
	return Loop(file, n)
}

// gotoLoop widens loop, nil or the outermost for or range around n, to
// every goto loop around n in body, n's function: leaving it depends only on
// its end (leavesLoop), so it is given as a block ending there.
func gotoLoop(info *types.Info, body *ast.BlockStmt, n ast.Node, loop ast.Stmt) ast.Stmt {
	span := &ast.BlockStmt{Rbrace: n.Pos()}
	if loop != nil {
		span.Rbrace = loop.End() - 1
	}
	found := false
	ast.Inspect(body, func(m ast.Node) bool {
		if b, ok := m.(*ast.BranchStmt); ok && b.Tok == token.GOTO && b.Pos() > n.Pos() {
			if label := info.Uses[b.Label]; label != nil && label.Pos() <= n.Pos() {
				span.Rbrace, found = max(span.Rbrace, b.End()-1), true
			}
		}
		return true
	})
	if !found {
		return loop
	}
	return span
}

// LeavesLoop reports whether every path through tail, statements inside
// loop, the outermost loop in its function (Loop or GotoLoop), leaves loop
// before the iteration ends: tail ends leaving (endsLeaving), and no jump in
// tail lands elsewhere in loop. A defer before tail then runs at function
// return before loop can start another iteration.
func LeavesLoop(info *types.Info, file *ast.File, loop ast.Stmt, tail []ast.Stmt) bool {
	return jumpsStayOrLeave(info, file, loop, tail) && endsLeaving(info, file, loop, tail)
}

// LeavingDefer returns, for a resource taken in loop, the outermost loop
// around it (Loop or GotoLoop), the first statement of rest, labels removed,
// that defers its release (defers), when every path after it leaves loop
// (LeavesLoop) or, for a goto loop, rest runs past its last goto back with
// no jump after the defer landing elsewhere in it, or nil. A deferred
// release in a loop runs at function return, not at the end of the
// iteration, so only that one releases the resource.
func LeavingDefer(info *types.Info, file *ast.File, loop ast.Stmt, rest []ast.Stmt, defers func(ast.Stmt) bool) ast.Stmt {
	if loop == nil {
		return nil
	}
	for j, s := range rest {
		if s := Unlabel(s); defers(s) {
			past := rest[len(rest)-1].End() >= loop.End() && jumpsStayOrLeave(info, file, loop, rest[j+1:])
			if past || LeavesLoop(info, file, loop, rest[j+1:]) {
				return s
			}
			return nil
		}
	}
	return nil
}

// ExitLeavesLoop reports whether n, an exit (Exit) inside loop, the
// outermost loop in its function (Loop or GotoLoop), leaves loop when it is
// taken: a return or a call Exit names always does (a test stop that may
// return stops when it is taken), a break or goto when it leavesLoop. A
// defer before n runs at n.
func ExitLeavesLoop(info *types.Info, file *ast.File, loop ast.Stmt, n ast.Node) bool {
	b, ok := n.(*ast.BranchStmt)
	return !ok || leavesLoop(info, file, loop, b)
}

// endsLeaving reports whether list's last statement leaves loop: a return, a
// call that never returns (panic, runtime.Goexit, a test stop that always
// stops, ProcessExit), a break of loop or of a statement around it, a goto
// past it, or an if/else chain, switch or select every branch of which ends
// leaving it (EveryBranch). A switch or select with a break that refers to
// it does not (Go spec, "Terminating statements"), and a clause ending in
// fallthrough leaves when the next clause does.
func endsLeaving(info *types.Info, file *ast.File, loop ast.Stmt, list []ast.Stmt) bool {
	if len(list) == 0 {
		return false
	}
	switch last := Unlabel(list[len(list)-1]).(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.ExprStmt:
		call, ok := ast.Unparen(last.X).(*ast.CallExpr)
		return ok && (objident.Builtin(info, call, "panic") || objident.PkgFunc(info, call, "runtime") == "Goexit" ||
			testident.AlwaysStops(info, call) || ProcessExit(info, call))
	case *ast.BranchStmt:
		return last.Tok != token.FALLTHROUGH && leavesLoop(info, file, loop, last)
	case *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
		if brokenOutOf(info, file, last) {
			return false
		}
	}
	return EveryBranch(list[len(list)-1], func(l []ast.Stmt) bool {
		return endsFallthrough(l) || endsLeaving(info, file, loop, l)
	})
}

// endsFallthrough reports whether list, a switch clause's statements, ends
// in a fallthrough: the next clause decides.
func endsFallthrough(list []ast.Stmt) bool {
	if len(list) == 0 {
		return false
	}
	b, ok := Unlabel(list[len(list)-1]).(*ast.BranchStmt)
	return ok && b.Tok == token.FALLTHROUGH
}

// brokenOutOf reports whether a break in stmt, a switch or select, refers to
// it: control then goes on after stmt.
func brokenOutOf(info *types.Info, file *ast.File, stmt ast.Stmt) bool {
	found := false
	ast.Inspect(stmt, func(n ast.Node) bool {
		b, ok := n.(*ast.BranchStmt)
		found = found || ok && b.Tok == token.BREAK && jumpTarget(info, file, b) == ast.Node(stmt)
		return !found
	})
	return found
}

// ProcessExit reports whether call ends the process: os.Exit, syscall.Exit,
// log.Fatal* or (*log.Logger).Fatal*. No deferred call runs, so Exit does
// not name it.
func ProcessExit(info *types.Info, call *ast.CallExpr) bool {
	if objident.PkgFunc(info, call, "os") == "Exit" || objident.PkgFunc(info, call, "syscall") == "Exit" || isFatal(objident.PkgFunc(info, call, "log")) {
		return true
	}
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || !isFatal(fn.Name()) {
		return false
	}
	recv := fn.Signature().Recv()
	return recv != nil && typeident.IsOrPtr(recv.Type(), "log", "Logger")
}

func isFatal(name string) bool {
	return name == "Fatal" || name == "Fatalf" || name == "Fatalln"
}

// jumpsStayOrLeave reports whether every break, continue and goto in tail
// lands in tail or leaves loop (leavesLoop). A jump in a function literal
// lands in it, so in tail.
func jumpsStayOrLeave(info *types.Info, file *ast.File, loop ast.Stmt, tail []ast.Stmt) bool {
	ok := true
	for _, stmt := range tail {
		ast.Inspect(stmt, func(n ast.Node) bool {
			if b, isBranch := n.(*ast.BranchStmt); isBranch && b.Tok != token.FALLTHROUGH {
				t := jumpTarget(info, file, b)
				inTail := t != nil && tail[0].Pos() <= t.Pos() && t.End() <= tail[len(tail)-1].End()
				ok = ok && (inTail || leavesLoop(info, file, loop, b))
			}
			return ok
		})
	}
	return ok
}

// leavesLoop reports whether b, a break or goto, jumps out of loop: a break
// of a statement that ends at or after loop's end (loop, one around it, or a
// for that a goto loop covers only in part), or a goto to a label after it
// (one before it, or loop's own, enters it again). A continue never does: it
// starts another iteration of some loop.
func leavesLoop(info *types.Info, file *ast.File, loop ast.Stmt, b *ast.BranchStmt) bool {
	t := jumpTarget(info, file, b)
	switch {
	case t == nil, b.Tok == token.CONTINUE:
		return false
	case b.Tok == token.GOTO:
		return t.Pos() >= loop.End()
	}
	return t.End() >= loop.End()
}

// jumpTarget returns the statement b, a break, continue or goto, jumps to:
// its label's statement (the labeled statement itself for a goto), or for an
// unlabeled break or continue the innermost loop (or, for a break, switch or
// select) around it. It is nil when none is found.
func jumpTarget(info *types.Info, file *ast.File, b *ast.BranchStmt) ast.Node {
	if b.Label != nil {
		var target ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			if ls, ok := n.(*ast.LabeledStmt); ok && info.Defs[ls.Label] == info.Uses[b.Label] {
				target = ls.Stmt
				if b.Tok == token.GOTO {
					target = ls
				}
			}
			return target == nil
		})
		return target
	}
	path, _ := astutil.PathEnclosingInterval(file, b.Pos(), b.End())
	for _, n := range path[1:] {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			return n
		case *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			if b.Tok == token.BREAK {
				return n
			}
		case *ast.FuncLit:
			return nil
		}
	}
	return nil
}
