package blankvar

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports an interface assertion that builds a value, and a blank
// placeholder that silences the compiler.
var Analyzer = &analysis.Analyzer{
	Name: "blankvar",
	Doc: `reports an interface assertion var _ I = v that builds a value, and a var _ = x, var _ T or _ = x placeholder that silences the compiler

Interface assertion var _ I = v (at any level; I an interface type, not a type
parameter) whose v builds a value: &T{…}, new(T), a non-empty composite
literal, or a call that is not a conversion and returns a non-interface value
→ the zero value ((*T)(nil), T{}, T(nil), T(0), T("") or T(false), by v's
type); nil, conversions and T{} are not reported. Debug placeholder that
silences the compiler: a package-level var _ = x with x an identifier or
selector, a package-level var _ T with no value, or a function-scope _ = x of
a local variable → use x or delete it. Not reported: var _ = f() (a side
effect), var _ T of an array type (an array-length assertion), _ = x[i] (a
bounds-check hint), _ = p of a parameter, result or receiver (it marks p
unused on purpose), and specs or assignments with more than one name; _test.go
files included

(Uber: verify interface compliance; Effective Go: the blank identifier)`,
	URL: rulesurl.TR("blankvar"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.VAR {
				for _, spec := range gd.Specs {
					if vs, ok := spec.(*ast.ValueSpec); ok {
						placeholder(pass, vs)
					}
				}
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ValueSpec:
				assertion(pass, n)
			case *ast.AssignStmt:
				silencer(pass, n)
			}
			return true
		})
	}
	return nil, nil
}

// assertion reports vs when it is var _ I = v, at any level, with I an
// interface type and v a value it builds (builds).
func assertion(pass *analysis.Pass, vs *ast.ValueSpec) {
	info := pass.TypesInfo
	if !blank(vs) || vs.Type == nil || len(vs.Values) != 1 || !builds(info, vs.Values[0]) {
		return
	}
	iface := info.TypeOf(vs.Type)
	if _, param := types.Unalias(iface).(*types.TypeParam); param || !types.IsInterface(iface) {
		return
	}
	t := info.TypeOf(vs.Values[0])
	name := types.TypeString(t, types.RelativeTo(pass.Pkg))
	pass.Reportf(vs.Pos(), "interface assertion builds a %s value; use the zero value %s (Uber: verify interface compliance)", name, zero(t, name))
}

// builds reports whether v builds a value rather than naming a zero value:
// &T{…}, a non-empty composite literal, or a call that is not a conversion
// and returns a value that is not an interface (new(T) among them).
func builds(info *types.Info, v ast.Expr) bool {
	switch v := ast.Unparen(v).(type) {
	case *ast.UnaryExpr:
		_, lit := ast.Unparen(v.X).(*ast.CompositeLit)
		return v.Op == token.AND && lit
	case *ast.CompositeLit:
		return len(v.Elts) > 0
	case *ast.CallExpr:
		return !info.Types[v.Fun].IsType() && !types.IsInterface(info.TypeOf(v))
	}
	return false
}

// zero returns the zero value of t, printed as name, written as Uber's
// examples write it: (*E)(nil) for a pointer to E, T{} for a struct or array,
// T(0), T("") or T(false) for a numeric, string or bool type, *new(T) for a
// type parameter, and T(nil) otherwise.
func zero(t types.Type, name string) string {
	if _, ok := types.Unalias(t).(*types.TypeParam); ok {
		return "*new(" + name + ")"
	}
	if _, ok := types.Unalias(t).(*types.Pointer); ok {
		return "(" + name + ")(nil)"
	}
	switch u := t.Underlying().(type) {
	case *types.Struct, *types.Array:
		return name + "{}"
	case *types.Basic:
		switch {
		case u.Info()&types.IsNumeric != 0:
			return name + "(0)"
		case u.Info()&types.IsString != 0:
			return name + `("")`
		case u.Info()&types.IsBoolean != 0:
			return name + "(false)"
		}
	}
	return name + "(nil)"
}

// placeholder reports vs, a package-level spec, when it is var _ = x with x
// an identifier or selector, or var _ T with no value and T not an array
// type: an array length can assert a constant relation (var _ [N-M]struct{}).
func placeholder(pass *analysis.Pass, vs *ast.ValueSpec) {
	if !blank(vs) {
		return
	}
	switch {
	case vs.Type == nil && len(vs.Values) == 1:
		x := ast.Unparen(vs.Values[0])
		switch x.(type) {
		case *ast.Ident, *ast.SelectorExpr:
			report(pass, vs, "var _ = "+exprident.Print(x), x)
		}
	case vs.Type != nil && len(vs.Values) == 0:
		if _, array := pass.TypesInfo.TypeOf(vs.Type).Underlying().(*types.Array); !array {
			report(pass, vs, "var _ "+exprident.Print(vs.Type), vs.Type)
		}
	}
}

// silencer reports as when it is _ = x with x a local variable. A parameter,
// result or receiver is not one: _ = p marks it unused on purpose.
func silencer(pass *analysis.Pass, as *ast.AssignStmt) {
	if as.Tok != token.ASSIGN || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return
	}
	lhs, ok := as.Lhs[0].(*ast.Ident)
	x, isIdent := ast.Unparen(as.Rhs[0]).(*ast.Ident)
	if !ok || lhs.Name != "_" || !isIdent {
		return
	}
	if v, ok := pass.TypesInfo.Uses[x].(*types.Var); ok && v.Kind() == types.LocalVar {
		report(pass, as, "_ = "+x.Name, x)
	}
}

func report(pass *analysis.Pass, at ast.Node, form string, x ast.Expr) {
	pass.Reportf(at.Pos(), "%s is a placeholder that silences the compiler; use %s or delete it (Effective Go: the blank identifier)", form, exprident.Print(x))
}

// blank reports whether vs declares the one name _.
func blank(vs *ast.ValueSpec) bool {
	return len(vs.Names) == 1 && vs.Names[0].Name == "_"
}
