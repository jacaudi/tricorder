package docident

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"
)

func TestOf(t *testing.T) {
	tests := []struct {
		name string
		src  string
		spec string // the spec asked about: its type or first value name, or import path
		want string // the doc comment's text; empty means nil
	}{
		{"grouped-type-own-doc-beats-decl", "// decl\ntype (\n\t// own\n\tA int\n)", "A", "own\n"},
		{"grouped-type-own-doc-only", "type (\n\t// own\n\tA int\n)", "A", "own\n"},
		{"grouped-type-falls-back-to-decl", "// decl\ntype (\n\tA int\n)", "A", "decl\n"},
		{"grouped-type-no-doc", "type (\n\tA int\n)", "A", ""},
		{"ungrouped-type-decl-doc", "// D\ntype T int", "T", "D\n"},
		{"ungrouped-type-no-doc", "type T int", "T", ""},
		{"grouped-var-own-doc-beats-decl", "// decl\nvar (\n\t// own\n\tv int\n)", "v", "own\n"},
		{"grouped-var-falls-back-to-decl", "// decl\nvar (\n\tv int\n)", "v", "decl\n"},
		{"grouped-var-no-doc", "var (\n\tv int\n)", "v", ""},
		{"ungrouped-var-decl-doc", "// V\nvar v int", "v", "V\n"},
		{"grouped-const-own-doc-beats-decl", "// decl\nconst (\n\t// own\n\tc = 1\n)", "c", "own\n"},
		{"grouped-const-falls-back-to-decl", "// decl\nconst (\n\tc = 1\n)", "c", "decl\n"},
		{"grouped-const-no-doc", "const (\n\tc = 1\n)", "c", ""},
		{"grouped-import-own-doc-beats-decl", "// decl\nimport (\n\t// own\n\t\"os\"\n)", "os", "own\n"},
		{"grouped-import-falls-back-to-decl", "// decl\nimport (\n\t\"os\"\n)", "os", "decl\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gd, spec := find(t, tt.src, tt.spec)
			got := Of(gd, spec)
			if tt.want == "" {
				if got != nil {
					t.Fatalf("Of = %q, want nil", got.Text())
				}
				return
			}
			if got == nil {
				t.Fatalf("Of = nil, want %q", tt.want)
			}
			if got.Text() != tt.want {
				t.Errorf("Of = %q, want %q", got.Text(), tt.want)
			}
		})
	}
}

// find parses src as a package body and returns the declaration and spec
// that name identifies.
func find(t *testing.T, src, name string) (*ast.GenDecl, ast.Spec) {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "p.go", "package p\n"+src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, s := range gd.Specs {
			if specName(t, s) == name {
				return gd, s
			}
		}
	}
	t.Fatalf("no spec %q in %q", name, src)
	return nil, nil
}

func specName(t *testing.T, s ast.Spec) string {
	t.Helper()
	switch s := s.(type) {
	case *ast.TypeSpec:
		return s.Name.Name
	case *ast.ValueSpec:
		return s.Names[0].Name
	case *ast.ImportSpec:
		path, err := strconv.Unquote(s.Path.Value)
		if err != nil {
			t.Fatal(err)
		}
		return path
	}
	t.Fatalf("unexpected spec %T", s)
	return ""
}
