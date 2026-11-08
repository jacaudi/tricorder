package objident

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestDeclared(t *testing.T) {
	fset := token.NewFileSet()
	var files []*ast.File
	for name, src := range map[string]string{
		"a.go": "package p\n\nfunc Run() {}\n",
		"b.go": "package p\n\nimport strs \"strings\"\n\nvar _ = strs.ToUpper\n",
	} {
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	pkg, err := (&types.Config{Importer: importer.Default()}).Check("p", fset, files, nil)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		want bool
	}{
		{"Run", true},
		{"strs", true},
		{"Walk", false},
		{"ToUpper", false},
	}
	for _, tt := range tests {
		if got := Declared(pkg, tt.name); got != tt.want {
			t.Errorf("Declared(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
}
