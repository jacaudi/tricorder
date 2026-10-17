package refrecv

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

// Analyzer reports a pointer receiver on a map, channel or function type.
var Analyzer = &analysis.Analyzer{
	Name: "refrecv",
	Doc:  "reports a pointer receiver on a map, chan or func type that no method reassigns; use a value receiver (Go code review comments: receiver type)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-refrecv",
	Run:  run,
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
			if recv, t, _ := receiver(info, fn); t != nil && reassigns(info, fn.Body, recv) {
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

// reassigns reports whether body assigns through recv, as *recv = …, alone
// or in a multi-assignment, function literals included.
func reassigns(info *types.Info, body *ast.BlockStmt, recv *types.Var) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if as, ok := n.(*ast.AssignStmt); ok {
			for _, lhs := range as.Lhs {
				if star, ok := ast.Unparen(lhs).(*ast.StarExpr); ok && stmtident.IsVar(info, star.X, recv) {
					found = true
				}
			}
		}
		return !found
	})
	return found
}
