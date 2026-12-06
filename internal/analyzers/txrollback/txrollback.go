package txrollback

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
	"github.com/jacaudi/tricorder/internal/varident"
)

// Analyzer reports a transaction still open at an exit or past its
// statement list.
var Analyzer = &analysis.Analyzer{
	Name: "txrollback",
	Doc: `reports a transaction from Begin that an exit leaves neither committed nor rolled back

tx, err := x.Begin / BeginTx / Beginx / BeginTxx(...), var tx, err = …, or
tx, err = … where tx is a local declared without a value earlier in the
same statement list and assigned nowhere else, whose first result's type
has Commit and Rollback methods (database/sql, sqlx, bun, pgx: no library
list): reported when tx is _ (discarded) unless
a test checks Begin failed next (if err == nil { t.Fatal(…) }, or testify's
Error, ErrorIs, ErrorAs, ErrorContains or EqualError on err, or its f
form), else when still open at a return, goto, panic, runtime.Goexit,
test-stopping call or a break / continue that leaves the checked statements,
or at the end of its statement list. Released by a statement that calls
tx.Commit or tx.Rollback (also through an embedded field: sqlx's
tx.Tx.Commit), a deferred one (defer tx.Rollback(), defer tx.Rollback(ctx),
or a deferred closure that calls it; a deferred closure before an = Begin
covers the exits after it, a direct defer there binds a nil tx), or an
if/else chain ending in else,
switch with default or select, labeled or not, that releases in every
branch, as lockdefer counts an unlock: one in a bare block { … } counts, and
a goto is not an exit when it jumps back to a label after Begin (a goto
loop) or ahead to a label from which tx is released; the if err !=
nil (or nil != err), or test stop given err (require.NoError(t, err)), right
after Begin is skipped. In a loop a deferred Rollback or Commit runs at
function return, not at the end of the iteration, so the transaction keeps
its connection: it ends tx only as a statement of Begin's list after which
every path leaves every loop around Begin in its function, as lockdefer
counts a deferred unlock: a return, a call that never returns (panic,
runtime.Goexit, a test stop that always stops such as t.Fatal or
require.FailNow, or a process exit, os.Exit, syscall.Exit or log.Fatal*,
after which no iteration runs), a break of the outermost loop or of a
statement around it, or an if/else chain ending in else, switch with default or select that leaves in every branch (a
clause ending in fallthrough leaves when the next one does) and that no
break leaves. Otherwise it covers only an exit after it that leaves every
loop when taken: a return, panic, runtime.Goexit or test stop (a
require.NoError that stops runs the deferred Rollback), or a break of the
outermost loop or of a statement around it (one in every branch of an
if/else chain, switch or select, in a bare block or labeled covers none: a
known false report, as is a block after it that ends in a switch, an
if/else or a panic rather than a plain return, reported by the end of its
block). A continue, a break of an inner loop or of that switch or select, a
require assertion such as require.NoError last (it returns when it holds),
a fallthrough or the end of the iteration after it leaves tx open. In a
function that contains a goto, the loop rule and a deferred closure before
an assigned Begin are not applied; such a function is judged as a single
straight list as before (issue #85 moves path questions to
golang.org/x/tools/go/cfg); a goto in a nested function literal belongs to
that literal. go tx.Commit() and go tx.Rollback() do not release:
the call can run after the function returns, and so after its caller
expects the work committed. Not checked: a tx used other than as tx.<method>
(returned, stored, passed to a call, also as an embedded field such as
tx.Tx, or a tx.Commit or tx.Rollback method
value: ownership moves) or released in a closure that is not deferred, a tx
assigned with = in a loop or a branch, more than once, or as a parameter,
named result or package variable (it may be ended where the check does not
look), a tx in a var group of several specs, and
pgx.BeginFunc / BeginTxFunc, which manage the transaction.
Report only (D133).

(go-standards §10.4)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-txrollback",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		stmtident.Lists(f, func(list []ast.Stmt) {
			for i, stmt := range list {
				if t, ok := begin(pass.TypesInfo, stmt); ok && (!t.assigned || t.soleAssign(pass.TypesInfo, f, list[:i])) {
					t.check(pass, f, list[i+1:])
				}
			}
		})
	}
	return nil, nil
}

// tx is a transaction a Begin statement declares.
type tx struct {
	call  *ast.CallExpr
	v     *types.Var // the transaction, or nil when Begin's is discarded (_)
	err   *types.Var // Begin's error result, or nil
	begin string     // the Begin method's name
	ctx   string     // Rollback's argument: Begin's first, when Rollback takes a context
	// assigned is set when Begin assigns v, declared elsewhere, with = or a
	// := that reuses it.
	assigned bool
}

// soleAssign reports whether t's Begin assigns a local declared earlier in
// before, the statements before Begin in its list, and assigned nowhere
// else in file. A tx declared outside the list, as one assigned in a loop
// or a branch is, may be ended after the list, where check does not look.
func (t tx) soleAssign(info *types.Info, file *ast.File, before []ast.Stmt) bool {
	declared := slices.ContainsFunc(before, func(s ast.Stmt) bool { return s.Pos() <= t.v.Pos() && t.v.Pos() < s.End() })
	return declared && varident.AssignedOnce(info, file, t.v)
}

// begin returns the transaction stmt declares or assigns when stmt is tx, …
// := <x>.Begin(…), BeginTx, Beginx or BeginTxx, tx, … = …, or var tx, … =
// …, and tx's type has Commit and Rollback methods. tx may be _.
func begin(info *types.Info, stmt ast.Stmt) (tx, bool) {
	lhs, rhs := sides(stmt)
	if len(rhs) != 1 {
		return tx{}, false
	}
	call, ok := ast.Unparen(rhs[0]).(*ast.CallExpr)
	if !ok {
		return tx{}, false
	}
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || !slices.Contains([]string{"Begin", "BeginTx", "Beginx", "BeginTxx"}, fn.Name()) {
		return tx{}, false
	}
	v, assigned, ok := target(info, lhs[0])
	if !ok {
		return tx{}, false
	}
	typ := info.TypeOf(call)
	if tup, ok := typ.(*types.Tuple); ok && tup.Len() > 0 {
		typ = tup.At(0).Type()
	}
	rollback, ok := method(typ, "Rollback")
	if _, commits := method(typ, "Commit"); !ok || !commits {
		return tx{}, false
	}
	t := tx{call: call, v: v, begin: fn.Name(), ctx: rollbackArg(rollback, call), assigned: assigned}
	if len(lhs) == 2 {
		if id, ok := lhs[1].(*ast.Ident); ok {
			t.err, _ = info.ObjectOf(id).(*types.Var)
		}
	}
	return t, true
}

// target resolves Begin's first left-hand side e: the variable, nil for _,
// and whether the statement assigns a variable declared elsewhere (= or a :=
// that reuses it). ok is false when e is not an identifier of a variable.
func target(info *types.Info, e ast.Expr) (v *types.Var, assigned, ok bool) {
	id, _ := e.(*ast.Ident)
	switch {
	case id == nil:
		return nil, false, false
	case id.Name == "_":
		return nil, false, true
	}
	v, ok = info.ObjectOf(id).(*types.Var)
	return v, info.Defs[id] == nil, ok
}

// rollbackArg returns the argument of rollback written after Begin's call:
// none, or, when it takes a context, Begin's first argument.
func rollbackArg(rollback *types.Func, call *ast.CallExpr) string {
	switch {
	case rollback.Signature().Params().Len() == 0:
		return ""
	case len(call.Args) > 0:
		return exprident.Print(call.Args[0])
	}
	return "ctx"
}

// sides returns the two sides of stmt when it is :=, = or a var declaration
// of one spec.
func sides(stmt ast.Stmt) (lhs, rhs []ast.Expr) {
	switch s := stmt.(type) {
	case *ast.AssignStmt:
		if s.Tok == token.DEFINE || s.Tok == token.ASSIGN {
			return s.Lhs, s.Rhs
		}
	case *ast.DeclStmt:
		gd, ok := s.Decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR || len(gd.Specs) != 1 {
			return nil, nil
		}
		if vs, ok := gd.Specs[0].(*ast.ValueSpec); ok {
			for _, id := range vs.Names {
				lhs = append(lhs, id)
			}
			return lhs, vs.Values
		}
	}
	return nil, nil
}

// method returns the method name of an addressable value of type t.
func method(t types.Type, name string) (*types.Func, bool) {
	obj, _, _ := types.LookupFieldOrMethod(t, true, nil, name)
	fn, ok := obj.(*types.Func)
	return fn, ok
}

// check reports t unless rest, the statements after Begin in its list, ends
// it before any exit, or hands it on (escapes).
func (t tx) check(pass *analysis.Pass, file *ast.File, rest []ast.Stmt) {
	if t.v == nil {
		if len(rest) > 0 && t.expectsErr(pass.TypesInfo, rest[0]) {
			return
		}
		pass.Reportf(t.call.Pos(), "the transaction from %s is discarded, so nothing can commit or roll it back; keep it and defer a Rollback right after %s that handles its error (go-standards §10.4)", t.begin, t.begin)
		return
	}
	info := pass.TypesInfo
	if t.escapes(info, rest) {
		return
	}
	if len(rest) > 0 && t.errCheck(info, rest[0]) {
		rest = rest[1:]
	}
	name := t.v.Name()
	advice := fmt.Sprintf("defer a Rollback right after %s that handles its error: a binary logs it, a library joins it into a named err result, and where neither fits, defer %s.Rollback(%s) //nolint:errcheck // a no-op once Commit has run", t.begin, name, t.ctx)
	loop := stmtident.Loop(file, t.call)
	if loop != nil {
		advice = "move the transaction into a function that defers a Rollback that handles its error (a defer in the loop would run only when the function returns)"
	}
	// A function with a goto is judged as one straight list, as before the
	// loop rule: no loop rule and no walk outside the checked statement
	// (issue #85 moves path questions to go/cfg).
	plain := ownGoto(file, t.call)
	if plain {
		loop = nil
	}
	leaving := stmtident.LeavingDefer(info, file, loop, rest, func(s ast.Stmt) bool { return t.defers(info, s) })
	ends := func(s ast.Stmt) bool {
		return t.ends(info, s) || t.defers(info, s) && (loop == nil || s == leaving)
	}
	owned := t.owned(info, file, loop, plain)
	switch exit, kind, held := stmtident.Held(info, rest, ends, owned); {
	case exit != nil:
		pass.Reportf(t.call.Pos(), "%s from %s is neither committed nor rolled back at the %s on line %d; %s (go-standards §10.4)", name, t.begin, kind, pass.Fset.Position(exit.Pos()).Line, advice)
	case held && !endsInReturn(rest):
		pass.Reportf(t.call.Pos(), "%s from %s is neither committed nor rolled back by the end of its block; %s (go-standards §10.4)", name, t.begin, advice)
	}
}

// endsInReturn reports whether list ends in a return: its end is not
// reached, and Held has judged the return as an exit.
func endsInReturn(list []ast.Stmt) bool {
	if len(list) == 0 {
		return false
	}
	_, ok := list[len(list)-1].(*ast.ReturnStmt)
	return ok
}

// ownGoto reports whether the function around n, the innermost declaration
// or literal, has a goto of its own: one in a function literal nested in it
// belongs to that literal.
func ownGoto(file *ast.File, n ast.Node) bool {
	path, _ := astutil.PathEnclosingInterval(file, n.Pos(), n.End())
	i := slices.IndexFunc(path, func(p ast.Node) bool {
		_, decl := p.(*ast.FuncDecl)
		_, lit := p.(*ast.FuncLit)
		return decl || lit
	})
	found := false
	ast.Inspect(path[i], func(m ast.Node) bool {
		if _, lit := m.(*ast.FuncLit); lit && m != path[i] {
			return false
		}
		b, ok := m.(*ast.BranchStmt)
		found = found || ok && b.Tok == token.GOTO
		return !found
	})
	return found
}

// errCheck reports whether stmt checks Begin's error, where tx is not open:
// if err != nil { … }, or a test-stopping call given err
// (require.NoError(t, err)).
func (t tx) errCheck(info *types.Info, stmt ast.Stmt) bool {
	if t.err == nil {
		return false
	}
	switch s := stmt.(type) {
	case *ast.IfStmt:
		cond, ok := ast.Unparen(s.Cond).(*ast.BinaryExpr)
		isErr := func(x, y ast.Expr) bool {
			return stmtident.IsVar(info, x, t.err) && objident.Predeclared(info, y, "nil")
		}
		return ok && s.Init == nil && cond.Op == token.NEQ && (isErr(cond.X, cond.Y) || isErr(cond.Y, cond.X))
	case *ast.ExprStmt:
		call, ok := ast.Unparen(s.X).(*ast.CallExpr)
		return ok && testident.Stops(info, call) && slices.ContainsFunc(call.Args, func(a ast.Expr) bool { return stmtident.IsVar(info, a, t.err) })
	}
	return false
}

// expectsErr reports whether stmt is a test's check that Begin failed:
// if err == nil { … } whose body stops the test, or testify's assertion
// that err is not nil (testifyError).
func (t tx) expectsErr(info *types.Info, stmt ast.Stmt) bool {
	if t.err == nil {
		return false
	}
	isErr := func(e ast.Expr) bool { return stmtident.IsVar(info, e, t.err) }
	switch s := stmt.(type) {
	case *ast.IfStmt:
		cond, ok := ast.Unparen(s.Cond).(*ast.BinaryExpr)
		isNil := func(x, y ast.Expr) bool { return isErr(x) && objident.Predeclared(info, y, "nil") }
		return ok && s.Init == nil && cond.Op == token.EQL && (isNil(cond.X, cond.Y) || isNil(cond.Y, cond.X)) &&
			slices.ContainsFunc(s.Body.List, func(b ast.Stmt) bool { return stopsTest(info, b) })
	case *ast.ExprStmt:
		call, ok := ast.Unparen(s.X).(*ast.CallExpr)
		return ok && testifyError(info, call) && slices.ContainsFunc(call.Args, isErr)
	}
	return false
}

// stopsTest reports whether stmt is a call that stops the test (t.Fatal).
func stopsTest(info *types.Info, stmt ast.Stmt) bool {
	es, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := ast.Unparen(es.X).(*ast.CallExpr)
	return ok && testident.Stops(info, call)
}

// testifyError reports whether call is one of testify's require or assert
// assertions that an error is not nil.
func testifyError(info *types.Info, call *ast.CallExpr) bool {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != testident.RequirePath && fn.Pkg().Path() != testident.AssertPath {
		return false
	}
	return slices.Contains([]string{
		"Error", "Errorf", "ErrorIs", "ErrorIsf", "ErrorAs", "ErrorAsf",
		"ErrorContains", "ErrorContainsf", "EqualError", "EqualErrorf",
	}, fn.Name())
}

// escapes reports whether rest hands tx on: a use other than tx.<method>
// (returned, stored, passed to a call), also through embedded fields
// (commitAll(tx.Tx)), a tx.Commit or tx.Rollback method value, or a Commit or
// Rollback in a function literal that is not deferred.
func (t tx) escapes(info *types.Info, rest []ast.Stmt) bool {
	escaped := false
	deferred := map[*ast.FuncLit]bool{}
	called := map[ast.Expr]bool{}
	for _, stmt := range rest {
		ast.Inspect(stmt, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				called[ast.Unparen(n.Fun)] = true
			case *ast.DeferStmt:
				if lit, ok := ast.Unparen(n.Call.Fun).(*ast.FuncLit); ok {
					deferred[lit] = true
				}
			case *ast.FuncLit:
				escaped = escaped || !deferred[n] && t.calls(info, n.Body)
			case *ast.SelectorExpr:
				escaped = escaped || t.handedOn(info, n, called[n])
				if stmtident.IsVar(info, root(info, n.X), t.v) {
					return false
				}
			case *ast.Ident:
				escaped = escaped || info.Uses[n] == t.v
			}
			return !escaped
		})
	}
	return escaped
}

// ends reports whether stmt ends tx when it runs: it calls tx.Commit or
// tx.Rollback (an if or switch in its header). A go statement does not: its
// call may run after the function returns.
func (t tx) ends(info *types.Info, stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.ExprStmt, *ast.AssignStmt, *ast.ReturnStmt, *ast.DeclStmt:
		return t.calls(info, s)
	case *ast.IfStmt:
		return t.calls(info, s.Init) || t.calls(info, s.Cond)
	case *ast.SwitchStmt:
		return t.calls(info, s.Init) || t.calls(info, s.Tag)
	}
	return false
}

// defers reports whether stmt defers tx.Commit or tx.Rollback after Begin,
// or a function literal that calls one. A direct one before an = Begin binds
// tx's value at the defer, nil (Go spec, "Defer statements").
func (t tx) defers(info *types.Info, stmt ast.Stmt) bool {
	s, ok := stmt.(*ast.DeferStmt)
	if !ok {
		return false
	}
	lit, ok := ast.Unparen(s.Call.Fun).(*ast.FuncLit)
	return s.Pos() > t.call.Pos() && t.release(info, s.Call) || ok && t.calls(info, lit.Body)
}

// owned returns Held's owned predicate: whether tx is still open at an exit
// (endedBefore). In plain, a function with a goto, an end counts only in the
// exit and in the checked statement's nodes around it, deferred or not.
func (t tx) owned(info *types.Info, file *ast.File, loop ast.Stmt, plain bool) func(ast.Node, []ast.Node) bool {
	if plain {
		return func(n ast.Node, stack []ast.Node) bool {
			return !endedIn(n, stack, func(s ast.Stmt) bool { return t.ends(info, s) || t.defers(info, s) })
		}
	}
	return func(n ast.Node, _ []ast.Node) bool { return !t.endedBefore(info, file, loop, n) }
}

// endedBefore reports whether tx is ended at the exit n in a function with
// no goto: n or a statement enclosing it ends tx, or an earlier statement
// does in a list holding n, in its function (a deferred closure before an =
// Begin runs at n too). A deferred end runs at function return: for a Begin
// in loop, the outermost loop around it, it covers n only when n leaves loop
// (stmtident.ExitLeavesLoop), even where it is no release.
func (t tx) endedBefore(info *types.Info, file *ast.File, loop ast.Stmt, n ast.Node) bool {
	covers := loop == nil || stmtident.ExitLeavesLoop(info, file, loop, n)
	path, _ := astutil.PathEnclosingInterval(file, n.Pos(), n.End())
	stack := slices.Clone(path[slices.Index(path, n)+1:])
	slices.Reverse(stack)
	return endedIn(n, stack, func(s ast.Stmt) bool { return t.ends(info, s) || covers && t.defers(info, s) })
}

// endedIn reports whether ended holds for n, a statement of stack enclosing
// it, or an earlier statement in a list of stack holding n.
func endedIn(n ast.Node, stack []ast.Node, ended func(ast.Stmt) bool) bool {
	for _, a := range append(slices.Clip(stack), n) {
		if s, ok := a.(ast.Stmt); ok && ended(s) {
			return true
		}
	}
	for before := range stmtident.Earlier(n, stack) {
		if slices.ContainsFunc(before, ended) {
			return true
		}
	}
	return false
}

// calls reports whether n, outside function literals, calls tx.Commit or
// tx.Rollback.
func (t tx) calls(info *types.Info, n ast.Node) bool {
	if n == nil {
		return false
	}
	found := false
	ast.Inspect(n, func(m ast.Node) bool {
		if call, ok := m.(*ast.CallExpr); ok && t.release(info, call) {
			found = true
		}
		_, isLit := m.(*ast.FuncLit)
		return !found && !isLit
	})
	return found
}

// handedOn reports whether sel hands tx on: a tx.Commit or tx.Rollback method
// value (not called), or an embedded field of tx (tx.Tx).
func (t tx) handedOn(info *types.Info, sel *ast.SelectorExpr, called bool) bool {
	x := root(info, sel)
	return !called && t.releases(info, sel) || x != ast.Expr(sel) && stmtident.IsVar(info, x, t.v)
}

// release reports whether call is tx.Commit(…) or tx.Rollback(…).
func (t tx) release(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	return ok && t.releases(info, sel)
}

// releases reports whether sel is tx.Commit or tx.Rollback, through any
// embedded fields (sqlx's tx.Tx.Commit).
func (t tx) releases(info *types.Info, sel *ast.SelectorExpr) bool {
	return (sel.Sel.Name == "Commit" || sel.Sel.Name == "Rollback") && stmtident.IsVar(info, root(info, sel.X), t.v)
}

// root returns x without its embedded-field selectors: tx for tx.Tx.
func root(info *types.Info, x ast.Expr) ast.Expr {
	x = ast.Unparen(x)
	for {
		s, ok := x.(*ast.SelectorExpr)
		if !ok || info.Selections[s] == nil || info.Selections[s].Kind() != types.FieldVal {
			return x
		}
		if f, _ := info.Selections[s].Obj().(*types.Var); !f.Embedded() {
			return x
		}
		x = ast.Unparen(s.X)
	}
}
