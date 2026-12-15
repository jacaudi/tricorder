package sigchan

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a chan bool used only to signal.
var Analyzer = &analysis.Analyzer{
	Name: "sigchan",
	Doc: `reports a chan bool whose values are never read; use chan struct{}, close or a context.Context

chan bool local, unexported package-level variable or unexported field whose
every send is a constant and every receive discards its value (close allowed),
and which is never handed on except where it is made with make (a field may be
given a local made so, as a constructor does; a local stored in two fields
counts as handed on, so neither field is reported) → chan struct{}, close or a
context.Context; parameters, results and exported objects skipped

(Effective Go: channels)`,
	URL: rulesurl.TR("sigchan"),
	Run: run,
}

type checker struct {
	pass     *analysis.Pass
	unplaced map[*types.Var]bool         // signal objects with a use that may read a value or hand the channel on
	sources  map[*types.Var][]*types.Var // the signal objects whose channel each signal field is given
	handed   map[*types.Var]bool         // signal objects stored in a signal field
}

func run(pass *analysis.Pass) (any, error) {
	c := &checker{pass: pass, unplaced: map[*types.Var]bool{}, sources: map[*types.Var][]*types.Var{}, handed: map[*types.Var]bool{}}
	// Uses are placed in every file, generated ones included: a channel that
	// escapes or is read only in generated code still carries values.
	for _, f := range pass.Files {
		var stack []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			switch n := n.(type) {
			case *ast.Ident:
				if v := c.signal(pass.TypesInfo.ObjectOf(n)); v != nil && !c.placed(v, n, stack) {
					c.unplaced[v] = true
				}
			case *ast.CompositeLit:
				c.positional(n)
			}
			stack = append(stack, n)
			return true
		})
	}
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			if v := c.signal(pass.TypesInfo.Defs[id]); v != nil && !c.handed[v] && c.signalsOnly(v) {
				pass.Reportf(id.Pos(), "chan bool %s only signals: its values are never read; use chan struct{} and send struct{}{}; or close it to wake every receiver (a later send then panics); or a context.Context for cancellation (go-standards §13; Effective Go: channels)", id.Name)
			}
			return true
		})
	}
	return nil, nil
}

// signalsOnly reports whether every use of v, and of each variable whose
// channel v is given, only signals.
func (c *checker) signalsOnly(v *types.Var) bool {
	return !c.unplaced[v] && !slices.ContainsFunc(c.sources[v], func(s *types.Var) bool { return c.unplaced[s] })
}

// signal returns obj's origin when obj is a variable or field of type chan
// bool, in any direction and through aliases, that is not exported: a field
// or package-level variable with a capitalized name is exported, a local
// variable never is. A named channel or element type is not chan bool.
func (c *checker) signal(obj types.Object) *types.Var {
	v, ok := obj.(*types.Var)
	if !ok {
		return nil
	}
	v = v.Origin() // a field of an instantiated generic struct
	ch, ok := types.Unalias(v.Type()).(*types.Chan)
	if !ok || !types.Identical(ch.Elem(), types.Typ[types.Bool]) {
		return nil
	}
	if (v.IsField() || c.global(v)) && v.Exported() {
		return nil
	}
	return v
}

func (c *checker) global(v *types.Var) bool { return v.Parent() == c.pass.Pkg.Scope() }

// local reports whether e, through parentheses, is an identifier denoting a
// local signal variable, a parameter included.
func (c *checker) local(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	v := c.signal(c.pass.TypesInfo.Uses[id])
	return v != nil && !c.global(v)
}

// placed reports whether the identifier id, denoting the signal channel v,
// with ancestors stack, is a use the rule allows: a send of a constant, a
// receive that discards its value, a range with no variables, close, the
// field's declaration, a declaration or assignment that gives v a channel
// made in place, or a store of v in a signal field. Every other use, the
// declaration of a parameter or result among them, may read a value or hand
// the channel on.
func (c *checker) placed(v *types.Var, id *ast.Ident, stack []ast.Node) bool {
	var ref ast.Expr = id
	i := len(stack) - 1
	if sel, ok := stack[i].(*ast.SelectorExpr); ok && sel.Sel == id {
		ref, i = sel, i-1
	}
	ref, i = outer(ref, stack, i)
	if signals(c.pass.TypesInfo, ref, stack, i) || c.creates(v, ref, stack, i) {
		return true
	}
	// A channel stored in a signal field is handed on and never reported
	// itself; the field's own reference judges whether it is fresh. A second
	// store shares the channel between fields, each judged on its own uses,
	// so it counts as a use that may read a value: no field given it is
	// reported (plan ruling 21's one hop, into one field).
	if field := c.field(ref, stack[i]); field != nil {
		c.sources[field] = append(c.sources[field], v)
		if c.handed[v] {
			c.unplaced[v] = true
		}
		c.handed[v] = true
		return true
	}
	return false
}

// signals reports whether ref, the channel's reference with its parent at
// stack[i], sends a constant, receives and discards the value, ranges with
// no variables, or closes the channel.
func signals(info *types.Info, ref ast.Expr, stack []ast.Node, i int) bool {
	switch p := stack[i].(type) {
	case *ast.SendStmt:
		return p.Chan == ref && info.Types[p.Value].Value != nil
	case *ast.UnaryExpr:
		if p.Op != token.ARROW {
			return false
		}
		_, j := outer(p, stack, i-1)
		return discards(stack[j])
	case *ast.RangeStmt:
		return p.X == ref && (p.Key == nil || blank(p.Key)) && p.Value == nil
	case *ast.CallExpr:
		return objident.Builtin(info, p, "close")
	}
	return false
}

// creates reports whether ref, the reference to v with its parent at
// stack[i], declares the field v, declares v with no value, or gives v a
// fresh channel in a declaration, an assignment or a struct literal's key.
func (c *checker) creates(v *types.Var, ref ast.Expr, stack []ast.Node, i int) bool {
	switch p := stack[i].(type) {
	case *ast.AssignStmt:
		k := slices.Index(p.Lhs, ref)
		return k >= 0 && len(p.Rhs) == len(p.Lhs) && c.fresh(v, p.Rhs[k])
	case *ast.ValueSpec:
		name, _ := ref.(*ast.Ident) // nil for a selector among the values
		k := slices.Index(p.Names, name)
		return k >= 0 && (len(p.Values) == 0 || (len(p.Values) == len(p.Names) && c.fresh(v, p.Values[k])))
	case *ast.KeyValueExpr: // a struct literal's key is the field's bare name
		return v.IsField() && p.Key == ref && c.fresh(v, p.Value)
	case *ast.Field:
		_, inStruct := stack[i-2].(*ast.StructType) // Field, FieldList, StructType
		return inStruct
	}
	return false
}

// fresh reports whether value gives v a channel made in place: a make call,
// or, for a field, a local signal variable, as a constructor stores one it
// has just made. A local given its channel by another variable is not fresh
// itself, so a chain of variables is not followed.
func (c *checker) fresh(v *types.Var, value ast.Expr) bool {
	call, ok := ast.Unparen(value).(*ast.CallExpr)
	if ok && objident.Builtin(c.pass.TypesInfo, call, "make") {
		return true
	}
	return v.IsField() && c.local(value)
}

// field returns the signal field that ref, whose parent is parent, is the
// value of: in an assignment to the field, as the value of a struct
// literal's key, or as an element of an unkeyed struct literal.
func (c *checker) field(ref ast.Expr, parent ast.Node) *types.Var {
	info := c.pass.TypesInfo
	var obj types.Object
	switch p := parent.(type) {
	case *ast.AssignStmt:
		if k := slices.Index(p.Rhs, ref); k >= 0 && len(p.Lhs) == len(p.Rhs) {
			if sel, ok := ast.Unparen(p.Lhs[k]).(*ast.SelectorExpr); ok {
				obj = info.Uses[sel.Sel]
			}
		}
	case *ast.KeyValueExpr:
		if key, ok := p.Key.(*ast.Ident); ok && p.Value == ref {
			obj = info.Uses[key]
		}
	case *ast.CompositeLit:
		if st := structOf(info, p); st != nil {
			obj = st.Field(slices.Index(p.Elts, ref))
		}
	}
	if v := c.signal(obj); v != nil && v.IsField() {
		return v
	}
	return nil
}

// positional marks each signal field that an unkeyed struct literal gives a
// value other than a fresh channel: no identifier names the field there.
func (c *checker) positional(lit *ast.CompositeLit) {
	st := structOf(c.pass.TypesInfo, lit)
	if st == nil || len(lit.Elts) == 0 {
		return
	}
	if _, keyed := lit.Elts[0].(*ast.KeyValueExpr); keyed {
		return
	}
	for i, elt := range lit.Elts {
		if v := c.signal(st.Field(i)); v != nil && !c.fresh(v, elt) {
			c.unplaced[v] = true
		}
	}
}

// structOf returns the struct type of lit, a struct literal, its &T elided
// in an element literal included, or nil for any other literal or one with no
// recorded type.
func structOf(info *types.Info, lit *ast.CompositeLit) *types.Struct {
	t := info.TypeOf(lit)
	if t == nil {
		return nil
	}
	if ptr, ok := t.Underlying().(*types.Pointer); ok {
		t = ptr.Elem()
	}
	st, _ := t.Underlying().(*types.Struct)
	return st
}

// outer returns e wrapped in every parenthesis around it, and the index in
// stack of the node holding the outermost one; i is the index of e's parent.
func outer(e ast.Expr, stack []ast.Node, i int) (ast.Expr, int) {
	for {
		p, ok := stack[i].(*ast.ParenExpr)
		if !ok {
			return e, i
		}
		e, i = p, i-1
	}
}

// discards reports whether parent, the node holding a receive, drops the
// value received: the receive is a statement, a select case's
// communication included, or the one value of _ = <-ch (_ := does not
// compile).
func discards(parent ast.Node) bool {
	switch p := parent.(type) {
	case *ast.ExprStmt:
		return true
	case *ast.AssignStmt:
		return len(p.Lhs) == 1 && blank(p.Lhs[0])
	}
	return false
}

func blank(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "_"
}
