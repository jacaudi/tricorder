package stmtident

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"testing"
)

// parseBody type-checks func f(x int) { body } and returns its file, body and
// type info. A type error is ignored, so a body may hold a break with no loop.
func parseBody(t *testing.T, body string) (*ast.File, *ast.BlockStmt, *types.Info) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", "package p\nfunc g() {}\nfunc f(x int) {\n"+body+"\n}\n", 0)
	if err != nil {
		t.Fatalf("ParseFile(%q): %v", body, err)
	}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{}}
	_, _ = (&types.Config{Error: func(error) {}}).Check("p", fset, []*ast.File{file}, info)
	fn, ok := file.Decls[1].(*ast.FuncDecl)
	if !ok {
		t.Fatalf("Decls[1] is %T, want *ast.FuncDecl", file.Decls[1])
	}
	return file, fn.Body, info
}

func TestFirstExit(t *testing.T) {
	tests := []struct {
		body, want string
	}{
		{"x++; return", "return"},
		{"if x > 0 { panic(x) }", "panic"},
		{"goto end; end:", "goto"},
		{"if x > 0 { break }", "break"}, // leaves the checked statement
		{"for { break }", ""},
		{"for { continue }", ""},
		{"l: for { for { break l } }", ""},
		{"switch { case x > 0: break }", ""},
		{"func() { return }()", ""}, // a literal's return is its own
	}
	for _, tt := range tests {
		_, body, info := parseBody(t, tt.body)
		_, got := FirstExit(info, body, func(ast.Node, []ast.Node) bool { return true })
		if got != tt.want {
			t.Errorf("FirstExit(%q) = %q, want %q", tt.body, got, tt.want)
		}
	}
}

func TestEarlier(t *testing.T) {
	_, body, info := parseBody(t, "x++; x--; if x > 0 { x = 1; return }")
	var lens []int
	FirstExit(info, body, func(n ast.Node, stack []ast.Node) bool {
		for before := range Earlier(n, stack) {
			lens = append(lens, len(before))
		}
		return true
	})
	if want := []int{1, 2}; !slices.Equal(lens, want) {
		t.Errorf("Earlier lengths = %v, want %v (innermost first)", lens, want)
	}
}

func TestEveryBranch(t *testing.T) {
	returns := func(list []ast.Stmt) bool {
		return slices.ContainsFunc(list, func(s ast.Stmt) bool { _, ok := s.(*ast.ReturnStmt); return ok })
	}
	tests := []struct {
		body string
		want bool
	}{
		{"if x > 0 { return } else { return }", true},
		{"if x > 0 { return } else if x < 0 { return } else { return }", true},
		{"if x > 0 { return }", false},
		{"if x > 0 { return } else { x++ }", false},
		{"switch x { case 1: return; default: return }", true},
		{"switch x { case 1: return }", false},
		{"select { default: return }", true},
		{"select {}", false},
	}
	for _, tt := range tests {
		_, body, _ := parseBody(t, tt.body)
		if got := EveryBranch(body.List[0], returns); got != tt.want {
			t.Errorf("EveryBranch(%q) = %v, want %v", tt.body, got, tt.want)
		}
	}
}

func TestInLoop(t *testing.T) {
	tests := []struct {
		body string
		want bool
	}{
		{"g()", false},
		{"for { g() }", true},
		{"for range x { if x > 0 { g() } }", true},
		{"for { func() { g() }() }", false},
	}
	for _, tt := range tests {
		file, body, _ := parseBody(t, tt.body)
		var call ast.Node
		ast.Inspect(body, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok && call == nil {
				if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "g" {
					call = c
				}
			}
			return call == nil
		})
		if got := InLoop(file, call); got != tt.want {
			t.Errorf("InLoop(%q) = %v, want %v", tt.body, got, tt.want)
		}
	}
}
