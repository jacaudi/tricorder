package nocopy

import (
	"errors"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/printf"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/printident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a copied value of a type whose methods use a pointer receiver.
var Analyzer = &analysis.Analyzer{
	Name: "nocopy",
	Doc: `reports a copy of a value, such as a bytes.Buffer or strings.Builder, whose methods use a pointer receiver

Copy of an existing bytes.Buffer, bytes.Reader, strings.Builder,
strings.Reader, bufio.Reader, bufio.Writer, bufio.Scanner or hash/maphash.Hash
value, or of a struct or array holding one by value (recursively): an
identifier, selector, index expression or dereference on the right of =, := or
a var initializer, or passed as a call argument, to an interface parameter
too (m.Store(k, *b)); a range value variable over a slice, array or map of
one, or over a type parameter whose type terms all are (S ~[]bytes.Buffer);
a function, method or function-literal parameter, or value receiver, of such
a type. Not reported: return x, composite literals, call results, a print
call's interface operand (fmt.Println(*b): fmt only reads it, and ptrstringer
owns printing), and types holding a sync.Locker or noCopy (govet copylocks
reports them)

Use a pointer instead of copying.

(Go code review comments: copying)`,
	URL:      rulesurl.TR("nocopy"),
	Requires: []*analysis.Analyzer{printf.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	res, ok := pass.ResultOf[printf.Analyzer].(*printf.Result)
	if !ok {
		return nil, errors.New("printf analyzer result missing")
	}
	nullary := types.NewSignatureType(nil, nil, nil, nil, nil, false)
	c := checker{pass, res, types.NewInterfaceType([]*types.Func{
		types.NewFunc(token.NoPos, nil, "Lock", nullary),
		types.NewFunc(token.NoPos, nil, "Unlock", nullary),
	}, nil).Complete()}
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				c.values(n.Rhs)
			case *ast.ValueSpec:
				c.values(n.Values)
			case *ast.CallExpr:
				c.args(n)
			case *ast.RangeStmt:
				c.rangeValue(n)
			case *ast.FuncDecl:
				if n.Recv != nil {
					c.params(n.Recv)
				}
				c.params(n.Type.Params)
			case *ast.FuncLit:
				c.params(n.Type.Params)
			}
			return true
		})
	}
	return nil, nil
}

type checker struct {
	pass   *analysis.Pass
	res    *printf.Result
	locker *types.Interface // sync.Locker's methods, as copylocks declares them
}

// values reports each of exprs, the right-hand sides of an assignment or a
// var declaration, that copies an existing value.
func (c checker) values(exprs []ast.Expr) {
	for _, e := range exprs {
		c.existing(e)
	}
}

// args reports each argument of call that copies an existing value into a
// parameter, an interface one included (copylocks reports every argument). A
// print call's interface operands are skipped: ptrstringer owns printing, and
// fmt only reads the copy. A conversion to a type other than a function type
// has no signature.
func (c checker) args(call *ast.CallExpr) {
	sig, ok := c.pass.TypesInfo.TypeOf(call.Fun).Underlying().(*types.Signature)
	if !ok {
		return
	}
	_, printing := printident.Split(c.pass.TypesInfo, c.res, call)
	for i, arg := range call.Args {
		if p := param(sig, i); p != nil && (!printing || !types.IsInterface(p)) {
			c.existing(arg)
		}
	}
}

// param returns the type of the parameter that takes argument i of a call of
// sig, or nil when there is none: a single multi-value argument stands for
// several parameters. A slice spread with ... into a variadic parameter is
// never a hazard type, so it is matched with the element type too.
func param(sig *types.Signature, i int) types.Type {
	params := sig.Params()
	last := params.Len() - 1
	if sig.Variadic() && i >= last {
		if s, ok := params.At(last).Type().Underlying().(*types.Slice); ok {
			return s.Elem()
		}
		return params.At(last).Type() // a string spread into append's ...byte
	}
	if i <= last {
		return params.At(i).Type()
	}
	return nil
}

// existing reports e when it is an identifier, a selector, an index
// expression or a dereference, through parentheses: a value that already
// exists, not a composite literal or a call result.
func (c checker) existing(e ast.Expr) {
	tv, ok := c.pass.TypesInfo.Types[e]
	if !ok || !tv.IsValue() {
		return
	}
	t := tv.Type
	// v, ok := m[k] records the type of m[k] as (V, bool).
	if tuple, ok := t.(*types.Tuple); ok && tuple.Len() > 0 {
		t = tuple.At(0).Type()
	}
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.StarExpr:
		c.report(e, exprident.Print(e), t)
	}
}

// rangeValue reports the value variable of a range over a slice, array or
// map.
func (c checker) rangeValue(r *ast.RangeStmt) {
	if id, ok := r.Value.(*ast.Ident); r.Value == nil || ok && id.Name == "_" {
		return
	}
	info := c.pass.TypesInfo
	if container(info.TypeOf(r.X)) {
		c.report(r.Value, exprident.Print(r.Value), info.TypeOf(r.Value))
	}
}

// container reports whether t is a slice, array or map, or a type parameter
// whose constraint's type terms all are (one that can be ranged has some).
// go/types exports no core-type helper, so the terms are walked here; an
// embedded interface such as comparable is not one (a miss, never a false
// positive).
func container(t types.Type) bool {
	tp, ok := t.(*types.TypeParam)
	if !ok {
		switch t.Underlying().(type) {
		case *types.Slice, *types.Array, *types.Map:
			return true
		}
		return false
	}
	iface, ok := tp.Underlying().(*types.Interface)
	if !ok {
		return false
	}
	for et := range iface.EmbeddedTypes() {
		u, ok := et.(*types.Union)
		if !ok {
			if !container(et) {
				return false
			}
			continue
		}
		for term := range u.Terms() {
			if !container(term.Type()) {
				return false
			}
		}
	}
	return true
}

// params reports each parameter, or receiver, in fields: at its name, or at
// its type when it has none. A variadic parameter's type is a slice.
func (c checker) params(fields *ast.FieldList) {
	for _, field := range fields.List {
		t := c.pass.TypesInfo.TypeOf(field.Type)
		if len(field.Names) == 0 {
			c.report(field.Type, exprident.Print(field.Type), t)
		}
		for _, name := range field.Names {
			c.report(name, name.Name, t)
		}
	}
}

// report reports the copy at n, printed as expr, when t is a hazard type. The
// message prints the type an alias names, as mutexfield does.
func (c checker) report(n ast.Node, expr string, t types.Type) {
	if !holds(t) || c.locks(t) {
		return
	}
	c.pass.Reportf(n.Pos(), "%s copies a %s, whose methods use a pointer receiver; the copy shares or corrupts its buffer (a copied strings.Builder panics on use); use a pointer (Go code review comments: copying)", expr, types.TypeString(types.Unalias(t), types.RelativeTo(c.pass.Pkg)))
}

// holds reports whether t is one of D182's types, or a struct or array type
// holding one by value, recursively.
func holds(t types.Type) bool {
	if named, ok := types.Unalias(t).(*types.Named); ok && named.Obj().Pkg() != nil {
		switch named.Obj().Pkg().Path() + "." + named.Obj().Name() {
		case
			"bytes.Buffer", "bytes.Reader", "strings.Builder", "strings.Reader",
			"bufio.Reader", "bufio.Writer", "bufio.Scanner", "hash/maphash.Hash":
			return true
		}
	}
	switch u := t.Underlying().(type) {
	case *types.Struct:
		for f := range u.Fields() {
			if holds(f.Type()) {
				return true
			}
		}
	case *types.Array:
		return holds(u.Elem())
	}
	return false
}

// locks reports whether t, or its array element type, is a struct type
// copylocks reports a copy of: one whose pointer but not its value
// implements sync.Locker (sync.Mutex, noCopy), or that holds such a struct
// by value, recursively (x/tools go/analysis/passes/copylock lockPath).
func (c checker) locks(t types.Type) bool {
	for {
		a, ok := t.Underlying().(*types.Array)
		if !ok {
			break
		}
		t = a.Elem()
	}
	s, ok := t.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	if types.Implements(types.NewPointer(t), c.locker) && !types.Implements(t, c.locker) {
		return true
	}
	for f := range s.Fields() {
		if c.locks(f.Type()) {
			return true
		}
	}
	return false
}
