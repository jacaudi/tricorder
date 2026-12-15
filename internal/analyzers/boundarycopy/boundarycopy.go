package boundarycopy

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// gate is the version that has slices.Clone and maps.Clone (addendum §5).
const gate = "go1.21"

// Analyzer reports a locked method that returns a receiver slice or map
// field, and an exported method that stores a slice or map parameter in a
// receiver field, without a copy.
var Analyzer = &analysis.Analyzer{
	Name: "boundarycopy",
	Doc: `reports a method that locks and returns a receiver slice or map field, or an exported method that stores a slice or map parameter in one; copy it

A method whose body, outside function literals, calls Lock or RLock on a
sync.Mutex / sync.RWMutex reached from the receiver (r.mu, r.inner.mu, or r
embedding it) and returns a slice or map receiver field directly (return r.f;
each such result) → return a copy; an exported method (any receiver type) that
assigns a non-variadic slice or map parameter directly to a receiver field
(r.f = p, function literals included), unless the body reassigns the parameter
→ store a copy. On go1.21+ files the advice names slices.Clone / maps.Clone
when the package name is free or imported at the report. Constructors, struct
literals (&T{f: p}), unlocked returns (Uber's "be wary" is judgement; diyddns
WebAuthnID satisfies an interface) and copies (slices.Clone, maps.Clone,
append([]T(nil), p...)) are not reported; _test.go files included. Known false
positive (D153): a setter documented as taking ownership of its argument;
suppress with //nolint:tricorder // boundarycopy: <why>

(Uber: copy slices and maps at boundaries)`,
	URL: rulesurl.TR("boundarycopy"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		clones := gover.FileAtLeast(pass, f, gate)
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Body == nil || len(fn.Recv.List[0].Names) == 0 {
				continue
			}
			recv := pass.TypesInfo.Defs[fn.Recv.List[0].Names[0]]
			if recv == nil {
				continue
			}
			checkReturns(pass, fn, recv, clones)
			if fn.Name.IsExported() {
				checkStores(pass, fn, recv, clones)
			}
		}
	}
	return nil, nil
}

// checkReturns reports each slice or map receiver field fn returns directly
// (return r.f) when fn's body, outside function literals, locks a mutex
// reached from the receiver.
func checkReturns(pass *analysis.Pass, fn *ast.FuncDecl, recv types.Object, clones bool) {
	info := pass.TypesInfo
	mu := lockedMutex(info, fn.Body, recv)
	if mu == nil {
		return
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false // its returns leave the literal, not fn
		case *ast.ReturnStmt:
			for _, res := range n.Results {
				sel := receiverField(info, res, recv)
				if sel == nil {
					continue
				}
				if kind := kindOf(info.TypeOf(sel)); kind != "" {
					pass.Reportf(sel.Pos(), "%s locks %s but returns %s itself, so the caller reads the %s without the lock, racing with writers; %s (Uber: copy slices and maps at boundaries)",
						fn.Name.Name, exprident.Print(mu), exprident.Print(sel), kind, copyAdvice(pass, clones, "return", kind, sel))
				}
			}
		}
		return true
	})
}

// lockedMutex returns the operand x of the first x.Lock() or x.RLock() in
// body, outside function literals, that locks a sync.Mutex or sync.RWMutex
// reached from the receiver (r.mu, r.inner.mu, or r itself when it embeds
// the mutex).
func lockedMutex(info *types.Info, body *ast.BlockStmt, recv types.Object) ast.Expr {
	var mu ast.Expr
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
			fn, isFunc := typeutil.Callee(info, n).(*types.Func)
			if !ok || !isFunc || !fromReceiver(info, sel.X, recv) {
				break
			}
			switch fn.FullName() {
			case "(*sync.Mutex).Lock", "(*sync.RWMutex).Lock", "(*sync.RWMutex).RLock":
				mu = sel.X
			}
		}
		return mu == nil
	})
	return mu
}

// fromReceiver reports whether e, through parentheses, is the receiver or a
// chain of selectors rooted in it.
func fromReceiver(info *types.Info, e ast.Expr, recv types.Object) bool {
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.Ident:
			return info.Uses[x] == recv
		case *ast.SelectorExpr:
			e = x.X
		default:
			return false
		}
	}
}

// receiverField returns e, through parentheses, when it selects a field
// directly on the receiver: r.f, not r.g.f.
func receiverField(info *types.Info, e ast.Expr, recv types.Object) *ast.SelectorExpr {
	sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	x, ok := ast.Unparen(sel.X).(*ast.Ident)
	if s := info.Selections[sel]; !ok || info.Uses[x] != recv || s == nil || s.Kind() != types.FieldVal {
		return nil
	}
	return sel
}

// checkStores reports each assignment r.f = p in fn's body, nested function
// literals included, of a non-variadic slice or map parameter p that the
// body never assigns (p = slices.Clone(p) is a copy) to a receiver field.
func checkStores(pass *analysis.Pass, fn *ast.FuncDecl, recv types.Object, clones bool) {
	info := pass.TypesInfo
	obj, ok := info.Defs[fn.Name].(*types.Func)
	if !ok {
		return
	}
	sig := obj.Signature()
	n := sig.Params().Len()
	if sig.Variadic() {
		n-- // the call builds the variadic slice, unless it spreads one (f(s...))
	}
	params := map[types.Object]string{}
	for i := range n {
		p := sig.Params().At(i)
		if kind := kindOf(p.Type()); kind != "" {
			params[p] = kind
		}
	}
	type store struct {
		field *ast.SelectorExpr
		param *ast.Ident
	}
	var stores []store
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for i, lhs := range as.Lhs {
			if id, ok := ast.Unparen(lhs).(*ast.Ident); ok {
				delete(params, info.Uses[id]) // the body reassigns it
			}
			if as.Tok != token.ASSIGN || len(as.Lhs) != len(as.Rhs) {
				continue
			}
			p, isIdent := ast.Unparen(as.Rhs[i]).(*ast.Ident)
			if field := receiverField(info, lhs, recv); field != nil && isIdent {
				stores = append(stores, store{field, p})
			}
		}
		return true
	})
	owner := receiverName(recv.Type())
	for _, s := range stores {
		kind, ok := params[info.Uses[s.param]]
		if !ok {
			continue
		}
		pass.Reportf(s.field.Pos(), "%s stores the caller's %s %s in %s, so later changes by the caller alter %s; %s (Uber: copy slices and maps at boundaries)",
			fn.Name.Name, kind, s.param.Name, exprident.Print(s.field), owner, copyAdvice(pass, clones, "store", kind, s.param))
	}
}

// receiverName returns a receiver's type unqualified, T for T or *T.
func receiverName(t types.Type) string {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	return types.TypeString(t, func(*types.Package) string { return "" })
}

// kindOf returns "slice" or "map" for a type of that underlying type, and ""
// for any other.
func kindOf(t types.Type) string {
	switch t.Underlying().(type) {
	case *types.Slice:
		return "slice"
	case *types.Map:
		return "map"
	}
	return ""
}

// copyAdvice returns "<verb> slices.Clone(<x>)" or "<verb> maps.Clone(<x>)"
// when the file is go1.21+ and the package's name is free or imported at x,
// and "<verb> a copy" otherwise.
func copyAdvice(pass *analysis.Pass, clones bool, verb, kind string, x ast.Expr) string {
	pkg := kind + "s" // slices for a slice, maps for a map
	if clones && objident.PackageAt(pass.Pkg, x.Pos(), pkg) {
		return verb + " " + pkg + ".Clone(" + exprident.Print(x) + ")"
	}
	return verb + " a copy"
}
