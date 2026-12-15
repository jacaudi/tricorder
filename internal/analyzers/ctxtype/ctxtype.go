package ctxtype

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports custom context interfaces and parameters.
var Analyzer = &analysis.Analyzer{
	Name: "ctxtype",
	Doc: `reports an interface that includes context.Context, and a parameter of a custom context type

Named interface declared in the package, other than context.Context, that
embeds context.Context or whose method set includes all of its methods; a
parameter of a function, method or function literal (not a receiver) whose
type, after one pointer, is a named type declared in the package whose value
or pointer implements context.Context → take ctx context.Context

(Google style: custom contexts)`,
	URL: rulesurl.TR("ctxtype"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	c, ok := newChecker(pass)
	if !ok {
		return nil, nil
	}
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.TypeSpec:
				c.checkInterface(n)
			case *ast.FuncDecl:
				c.checkParams(n.Type) // n.Recv is not in n.Type
			case *ast.FuncLit:
				c.checkParams(n.Type)
			}
			return true
		})
	}
	return nil, nil
}

type checker struct {
	pass  *analysis.Pass
	ctx   *types.TypeName  // context.Context
	iface *types.Interface // its method set
}

// newChecker returns a checker for pass, and false when neither the package
// nor anything it imports, directly or not, is package context: then no
// type in it can include context.Context.
func newChecker(pass *analysis.Pass) (*checker, bool) {
	for _, p := range typeutil.Dependencies(pass.Pkg) {
		if p.Path() != "context" {
			continue
		}
		ctx, ok := p.Scope().Lookup("Context").(*types.TypeName)
		if !ok {
			return nil, false
		}
		iface, ok := ctx.Type().Underlying().(*types.Interface)
		return &checker{pass: pass, ctx: ctx, iface: iface}, ok
	}
	return nil, false
}

// checkInterface reports ts when it declares a named interface type, other
// than context.Context, whose method set includes all of context.Context's
// methods, by embedding it or not. An alias declares no named type.
func (c *checker) checkInterface(ts *ast.TypeSpec) {
	if ts.Assign.IsValid() {
		return
	}
	tn, ok := c.pass.TypesInfo.Defs[ts.Name].(*types.TypeName)
	if !ok || tn == c.ctx {
		return
	}
	// The underlying interface, so a generic interface needs no instance.
	// MissingMethod compares methods only: types.Implements also holds for
	// an interface whose type set is empty, such as interface{ int; string }.
	iface, ok := tn.Type().Underlying().(*types.Interface)
	if !ok {
		return
	}
	if missing, _ := types.MissingMethod(iface, c.iface, true); missing == nil {
		c.pass.Reportf(ts.Name.Pos(), "interface %s includes context.Context; pass a context.Context and carry the extra values as explicit parameters (Google style: custom contexts)", ts.Name.Name)
	}
}

// checkParams reports each parameter of ft whose type is a custom context
// type. An unnamed parameter is reported at its type, and printed as _.
func (c *checker) checkParams(ft *ast.FuncType) {
	for _, field := range ft.Params.List {
		if !c.custom(c.pass.TypesInfo.TypeOf(field.Type)) {
			continue
		}
		const format = "parameter %s has the custom context type %s; take ctx context.Context instead (Google style: custom contexts)"
		typ := exprident.Print(field.Type)
		if len(field.Names) == 0 {
			c.pass.Reportf(field.Type.Pos(), format, "_", typ)
		}
		for _, id := range field.Names {
			c.pass.Reportf(id.Pos(), format, id.Name, typ)
		}
	}
}

// custom reports whether t, after removing one pointer and looking through
// aliases, is a named type declared in the package, other than
// context.Context, whose value or pointer implements context.Context. A type
// parameter is not a named type, and a variadic parameter's type is a slice.
func (c *checker) custom(t types.Type) bool {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj() == c.ctx || named.Obj().Pkg() != c.pass.Pkg {
		return false
	}
	return types.Implements(named, c.iface) || types.Implements(types.NewPointer(named), c.iface)
}
