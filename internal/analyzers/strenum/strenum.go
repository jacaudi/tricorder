package strenum

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// shown is how many fixed strings the message lists.
const shown = 3

// Analyzer reports a string parameter compared with fixed strings.
var Analyzer = &analysis.Analyzer{
	Name: "strenum",
	Doc: `reports an exported function whose string parameter is compared with fixed strings

A parameter of the predeclared type string (an alias of it counts; a named
string type does not) of an exported function or method in a non-test,
non-generated file, whose body compares it with == or !=, or switches on it,
against two or more distinct non-empty string constants (the empty string is a
test for emptiness, not an enum value) → one diagnostic per parameter,
at its name, asking for a named string type with a constant for each value, so
the compiler rejects a misspelled one. The message lists up to three of the
values, sorted, then …. Functions named Parse… or Unmarshal… (UnmarshalText and
UnmarshalJSON among them), a method named Set (flag.Value), and functions that
return a named string type are skipped: they are the parser into the type.

Known false positive: a function that classifies free-form input, such as an
HTTP method or header value, compared with the fixed strings it knows about;
suppress it with //nolint:tricorder // strenum: <why>.

(go-standards §4.1)`,
	URL: rulesurl.TR("strenum"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if ok && fd.Body != nil && fd.Name.IsExported() && !isParser(pass.TypesInfo, fd) {
				check(pass, fd)
			}
		}
	}
	return nil, nil
}

// check reports each string parameter of fd that its body compares with two
// or more distinct string constants.
func check(pass *analysis.Pass, fd *ast.FuncDecl) {
	fixed := map[*types.Var]map[string]bool{}
	for _, field := range fd.Type.Params.List {
		for _, name := range field.Names {
			if v, ok := pass.TypesInfo.Defs[name].(*types.Var); ok && isString(v.Type()) {
				fixed[v] = map[string]bool{}
			}
		}
	}
	if len(fixed) == 0 {
		return
	}
	collect(pass.TypesInfo, fd.Body, fixed)
	for _, field := range fd.Type.Params.List {
		for _, name := range field.Names {
			v, _ := pass.TypesInfo.Defs[name].(*types.Var)
			if values := fixed[v]; len(values) >= 2 {
				pass.Reportf(name.Pos(), "parameter %s is compared with fixed strings (%s); declare a named string type with constants for them (go-standards §4.1)", name.Name, list(values))
			}
		}
	}
}

// collect adds to fixed[v] each string constant that body compares the
// parameter v with: by == or !=, or as a case of a switch on v. The empty string
// is not one: a test for emptiness is not an enum value.
func collect(info *types.Info, body *ast.BlockStmt, fixed map[*types.Var]map[string]bool) {
	// compared records the constant e names, when other is a parameter.
	compared := func(other, e ast.Expr) {
		id, ok := ast.Unparen(other).(*ast.Ident)
		if !ok {
			return
		}
		v, _ := info.Uses[id].(*types.Var)
		if s, isConst := constident.String(info, e); isConst && s != "" && fixed[v] != nil {
			fixed[v][s] = true
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			if n.Op == token.EQL || n.Op == token.NEQ {
				compared(n.X, n.Y)
				compared(n.Y, n.X)
			}
		case *ast.SwitchStmt:
			if n.Tag == nil {
				return true
			}
			for _, stmt := range n.Body.List {
				if clause, ok := stmt.(*ast.CaseClause); ok {
					for _, e := range clause.List {
						compared(n.Tag, e)
					}
				}
			}
		}
		return true
	})
}

// list renders the sorted values, quoted, at most shown of them, then … when
// there are more.
func list(values map[string]bool) string {
	sorted := slices.Sorted(func(yield func(string) bool) {
		for s := range values {
			if !yield(s) {
				return
			}
		}
	})
	more := len(sorted) > shown
	if more {
		sorted = sorted[:shown]
	}
	quoted := make([]string, len(sorted))
	for i, s := range sorted {
		quoted[i] = strconv.Quote(s)
	}
	out := strings.Join(quoted, ", ")
	if more {
		out += ", …"
	}
	return out
}

// isString reports whether t is the predeclared string, or an alias of it.
func isString(t types.Type) bool {
	return types.Unalias(t) == types.Typ[types.String]
}

// isParser reports whether fd is the parser into a named string type: a name
// that starts with Parse or Unmarshal, a method named Set (flag.Value), or a
// function with a result of a named string type.
func isParser(info *types.Info, fd *ast.FuncDecl) bool {
	name := fd.Name.Name
	if strings.HasPrefix(name, "Parse") || strings.HasPrefix(name, "Unmarshal") || fd.Recv != nil && name == "Set" {
		return true
	}
	fn, ok := info.Defs[fd.Name].(*types.Func)
	if !ok {
		return false
	}
	for v := range fn.Signature().Results().Variables() {
		if named, ok := types.Unalias(v.Type()).(*types.Named); ok && isString(named.Underlying()) {
			return true
		}
	}
	return false
}
