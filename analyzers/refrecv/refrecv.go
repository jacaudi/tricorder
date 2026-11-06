package refrecv

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

// Analyzer reports a pointer receiver on a map, channel or function type.
var Analyzer = &analysis.Analyzer{
	Name: "refrecv",
	Doc: `reports a pointer receiver on a map, chan or func type that no method reassigns

Pointer receiver on a type whose underlying type is a map, channel or
function, when no method of the type assigns through its pointer receiver (*r
= …, or *r as a range key or value) or passes it on (any use other than *r,
r.x, r == nil and r != nil: passing the receiver on, as a decoder's
json.Unmarshal(b, (*map[string]string)(r)) does, counts as a reassignment,
narrowing design §7.6), once per type at its first such method; slices skipped

Use a value receiver.

(Go code review comments: receiver type)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-refrecv",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	// Methods in every file count, generated ones included: a generated
	// method that reassigns its receiver needs the pointer too.
	reassigned := map[*types.TypeName]bool{}
	for _, f := range pass.Files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			// A value receiver passed on cannot reassign the caller's value.
			if recv, t, ptr := receiver(info, fn); ptr && reassigns(info, fn.Body, recv) {
				reassigned[t] = true
			}
		}
	}
	reported := map[*types.TypeName]bool{}
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			_, t, ptr := receiver(info, fn)
			kind := refKind(t)
			if !ptr || kind == "" || reassigned[t] || reported[t] {
				continue
			}
			reported[t] = true
			pass.Reportf(fn.Recv.List[0].Pos(), "%s is a %s type; its methods don't need a pointer receiver, because the value already refers to shared data; use a value receiver (Go code review comments: receiver type)", t.Name(), kind)
		}
	}
	return nil, nil
}

// receiver returns, for a method declaration fn, its receiver variable, the
// named type T the method belongs to, and whether the receiver is *T. Every
// result is zero for a function.
func receiver(info *types.Info, fn *ast.FuncDecl) (*types.Var, *types.TypeName, bool) {
	method, ok := info.Defs[fn.Name].(*types.Func)
	if !ok || fn.Recv == nil {
		return nil, nil, false
	}
	recv := method.Signature().Recv()
	t := recv.Type() // T or *T, where T may be an alias of the named type
	ptr, isPtr := t.(*types.Pointer)
	if isPtr {
		t = ptr.Elem()
	}
	t = types.Unalias(t)
	named, ok := t.(*types.Named)
	if !ok {
		return nil, nil, false
	}
	return recv, named.Obj(), isPtr // Obj is the origin's name for a generic T
}

// refKind returns "map", "chan" or "func" when t's underlying type is one,
// and "" otherwise, slices included: append needs the pointer.
func refKind(t *types.TypeName) string {
	if t == nil {
		return ""
	}
	switch t.Type().Underlying().(type) {
	case *types.Map:
		return "map"
	case *types.Chan:
		return "chan"
	case *types.Signature:
		return "func"
	}
	return ""
}

// reassigns reports whether body may assign through recv, function literals
// included: *recv on the left of an assignment, alone or in a
// multi-assignment, or as a range key or value; or a use of recv that passes
// the pointer on (passesOn), since the code it reaches may assign through
// it, as a decoder's json.Unmarshal(b, (*map[string]string)(recv)) does.
// Counting passing the receiver on as a reassignment narrows design §7.6 and
// reverses plan ruling 23's "passing r to a decoder does not count".
func reassigns(info *types.Info, body *ast.BlockStmt, recv *types.Var) bool {
	deref := func(e ast.Expr) bool {
		star, ok := ast.Unparen(e).(*ast.StarExpr)
		return ok && stmtident.IsVar(info, star.X, recv)
	}
	found := false
	ast.PreorderStack(body, nil, func(n ast.Node, stack []ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			found = found || slices.ContainsFunc(n.Lhs, deref)
		case *ast.RangeStmt:
			found = found || deref(n.Key) || deref(n.Value)
		case *ast.Ident:
			found = found || info.Uses[n] == recv && passesOn(info, n, stack)
		}
		return !found
	})
	return found
}

// passesOn reports whether id, a use of the receiver with ancestors stack,
// is anything but the operand of *id, the X of a selector id.x or an operand
// of id == nil or id != nil: an argument, a conversion, an assignment, a
// return, &id, or a copy p := id.
func passesOn(info *types.Info, id *ast.Ident, stack []ast.Node) bool {
	var e ast.Expr = id
	i := len(stack) - 1
	for ; i > 0; i-- {
		p, ok := stack[i].(*ast.ParenExpr)
		if !ok {
			break
		}
		e = p
	}
	switch p := stack[i].(type) {
	case *ast.StarExpr, *ast.SelectorExpr:
		return false
	case *ast.BinaryExpr:
		other := p.X
		if other == e {
			other = p.Y
		}
		return p.Op != token.EQL && p.Op != token.NEQ || !info.Types[other].IsNil()
	}
	return true
}
