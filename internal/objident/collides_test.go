package objident

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestCollides(t *testing.T) {
	fset := token.NewFileSet()
	var files []*ast.File
	for name, src := range map[string]string{
		"a.go": `package p

import strs "strings"

var _ = strs.ToUpper

func Run() {}

func _() {}

func Other() {}

func Outer() {
	{
		earlier := 1
		_ = earlier
	}
	x := 1
	{
		later := 2
		_ = later
	}
	_ = x
}
`,
		"b.go": "package p\n\nimport other \"strings\"\n\nvar _ = other.ToUpper\n",
	} {
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}}
	pkg, err := (&types.Config{Importer: importer.Default()}).Check("p", fset, files, info)
	if err != nil {
		t.Fatal(err)
	}
	def := func(name string) types.Object {
		for id, obj := range info.Defs {
			if id.Name == name && obj != nil {
				return obj
			}
		}
		t.Fatalf("no definition of %s", name)
		return nil
	}
	tests := []struct {
		name string
		obj  string
		new  string
		want bool
	}{
		{"package-level-free-name", "Run", "Walk", false},
		{"package-level-package-scope", "Run", "Other", true},
		{"package-level-own-files-import", "Run", "strs", true},
		{"package-level-other-files-import", "Run", "other", true},
		{"package-level-nested-scope-before-it", "Run", "earlier", true},
		{"package-level-nested-scope-after-it", "Run", "later", true},
		{"package-level-universe", "Run", "len", true},
		{"local-free-name", "x", "free", false},
		{"local-enclosing-package-scope", "x", "Other", true},
		{"local-enclosing-file-scope", "x", "strs", true},
		{"local-other-files-import", "x", "other", false},
		{"local-universe", "x", "len", true},
		{"local-later-nested-scope", "x", "later", true},
		{"local-earlier-unrelated-scope", "x", "earlier", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Collides(pkg, def(tt.obj), tt.new); got != tt.want {
				t.Errorf("Collides(%s, %q) = %v, want %v", tt.obj, tt.new, got, tt.want)
			}
		})
	}

	// A blank function is never declared in a scope, so it has no parent and
	// nothing to collide with.
	t.Run("blank-function", func(t *testing.T) {
		for id, obj := range info.Defs {
			if fn, ok := obj.(*types.Func); ok && id.Name == "_" {
				if Collides(pkg, fn, "Other") {
					t.Error("Collides(blank function) = true, want false")
				}
				return
			}
		}
		t.Fatal("no definition of the blank function")
	})
}
