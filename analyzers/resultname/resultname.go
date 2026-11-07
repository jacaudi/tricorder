package resultname

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports a named result whose name is its type's name.
var Analyzer = &analysis.Analyzer{
	Name: "resultname",
	Doc: `reports a named result whose name repeats its type

In a function, method or function literal, a named result whose name equals,
ignoring case, the name of its type's named type after removing one pointer
(node *Node, db *sql.DB, list List[T]) → one diagnostic per result name, at the
name, asking for a rename: the type already says what the value is. Aliases are
resolved first. The predeclared error is exempt (err error, D219), since a name
is acceptable when a deferred closure sets the result and telling that use
apart needs flow analysis; revive confusing-results wants names, so the fix is
a different name, not no name. Unnamed and blank results, two pointers, slices,
maps, type parameters and the result lists of function types and interface
methods are not reported; naked returns are nakedret's. Test files are checked
too.

(Go code review comments: named result parameters)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-resultname",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch fn := n.(type) {
			case *ast.FuncDecl:
				check(pass, fn.Type)
			case *ast.FuncLit:
				check(pass, fn.Type)
			}
			return true
		})
	}
	return nil, nil
}

// check reports each named result of ft whose name repeats its type.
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

// typeName returns the name of t's named type after removing aliases and one
// pointer, or "" when t is not one.
func typeName(t types.Type) string {
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	if named, ok := t.(*types.Named); ok {
		return named.Obj().Name()
	}
	return ""
}
