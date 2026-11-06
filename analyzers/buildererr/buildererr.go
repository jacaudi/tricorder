package buildererr

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports builders that return errors mid-chain, or that record
// errors which Build does not return.
var Analyzer = &analysis.Analyzer{
	Name: "buildererr",
	Doc: `reports a builder that returns an error mid-chain or whose Build drops the error it records

Builder (a struct with Build and a chain method returning it) that returns an
error mid-chain, or records errors in an error/[]error field while Build
returns no error

(go-standards §5.2)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-buildererr",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	// order keeps the reports deterministic: map iteration order is random.
	var order []*types.TypeName
	methods := map[*types.TypeName][]*types.Func{}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil {
				continue
			}
			fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func)
			if !ok {
				continue
			}
			tn := named(fn.Signature().Recv().Type())
			if tn == nil {
				continue
			}
			if _, seen := methods[tn]; !seen {
				order = append(order, tn)
			}
			methods[tn] = append(methods[tn], fn)
		}
	}
	for _, tn := range order {
		check(pass, tn, methods[tn])
	}
	return nil, nil
}

// named returns the type name of t or of the type t points to, or nil when
// that is not a named type.
func named(t types.Type) *types.TypeName {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	if n, ok := types.Unalias(t).(*types.Named); ok {
		return n.Obj()
	}
	return nil
}

// check reports tn when it is a builder: a struct type with a Build method
// and at least one other method whose first result is tn or *tn. methods
// are the methods declared in the pass's non-test files, in source order.
func check(pass *analysis.Pass, tn *types.TypeName, methods []*types.Func) {
	st, ok := tn.Type().Underlying().(*types.Struct)
	if !ok {
		return
	}
	var build *types.Func
	var chain []*types.Func
	for _, fn := range methods {
		res := fn.Signature().Results()
		switch {
		case fn.Name() == "Build":
			build = fn
		case res.Len() > 0 && named(res.At(0).Type()) == tn:
			chain = append(chain, fn)
		}
	}
	if build == nil || len(chain) == 0 {
		return
	}
	if res := build.Signature().Results(); hasErrorField(st) && (res.Len() == 0 || !typeident.IsError(res.At(res.Len()-1).Type())) {
		pass.Reportf(build.Pos(), "builder %s records errors but Build does not return one; return (%s) from Build (go-standards §5.2)", tn.Name(), withError(pass, res))
	}
	for _, fn := range chain {
		if res := fn.Signature().Results(); res.Len() == 2 && typeident.IsError(res.At(1).Type()) {
			pass.Reportf(fn.Pos(), "builder method %s returns an error mid-chain; record it in the builder and return it from Build (go-standards §5.2)", fn.Name())
		}
	}
}

// hasErrorField reports whether st has a field, named or embedded, of type
// error or []error (or an alias of either): the sticky error a builder
// records. A named slice type and a concrete error type do not count.
func hasErrorField(st *types.Struct) bool {
	for field := range st.Fields() {
		t := field.Type()
		if sl, ok := types.Unalias(t).(*types.Slice); ok {
			t = sl.Elem()
		}
		if typeident.IsError(t) {
			return true
		}
	}
	return false
}

// withError lists res's types, relative to the package, followed by error.
func withError(pass *analysis.Pass, res *types.Tuple) string {
	names := make([]string, 0, res.Len()+1)
	for v := range res.Variables() {
		names = append(names, types.TypeString(v.Type(), types.RelativeTo(pass.Pkg)))
	}
	return strings.Join(append(names, "error"), ", ")
}
