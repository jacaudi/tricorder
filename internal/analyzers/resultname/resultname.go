package resultname

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports a named result whose name is its type's name.
var Analyzer = &analysis.Analyzer{
	Name: "resultname",
	Doc: `reports a named result whose name repeats its type

In any function type (declaration, method, function literal, function type,
interface method), a named result whose name equals, ignoring case, the name of
its type's named type after removing one pointer (node *Node, db *sql.DB,
list List[T]) → one diagnostic per result name, at the name, asking for a
rename: the type already says what the value is. The type name is the one
written in the source: an alias counts under its own name, so store Store is
reported but db Store is not. A result of type error is exempt whatever its
name (err error, D219), since a name is acceptable when a deferred closure sets
the result and telling that use apart needs flow analysis; revive
confusing-results wants names, so the fix is a different name, not no name.
Unnamed and blank results, two pointers, slices, maps and type parameters are
not reported; naked returns are nakedret's. Test files are checked too.

(Go code review comments: named result parameters)`,
	URL: rulesurl.TR("resultname"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			if ft, ok := n.(*ast.FuncType); ok {
				check(pass, ft)
			}
			return true
		})
	}
	return nil, nil
}

// check reports each named result of ft whose name repeats its type, ft being
// any function type.
func check(pass *analysis.Pass, ft *ast.FuncType) {
	if ft.Results == nil {
		return
	}
	for _, field := range ft.Results.List {
		typ := pass.TypesInfo.TypeOf(field.Type)
		if typ == nil || typeident.IsError(typ) {
			continue
		}
		tname := typeName(typ)
		for _, name := range field.Names {
			if name.Name != "_" && strings.EqualFold(name.Name, tname) {
				pass.Reportf(name.Pos(), "result %s repeats its type %s; rename it (Go code review comments: named result parameters)", name.Name, exprident.Print(field.Type))
			}
		}
	}
}

// typeName returns the name, as written, of t after removing one pointer, or
// "" when t is not a named or alias type, or is the universe alias any. An
// alias is not resolved: its own name is the one the author repeated.
func typeName(t types.Type) string {
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	switch t := t.(type) {
	case *types.Alias:
		if t.Obj().Parent() == types.Universe {
			return "" // any: the language's name, not the author's
		}
		return t.Obj().Name()
	case *types.Named:
		return t.Obj().Name()
	}
	return ""
}
