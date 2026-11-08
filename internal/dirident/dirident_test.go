package dirident

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestGo(t *testing.T) {
	tests := []struct {
		name string
		src  string
		dir  string
		want bool
	}{
		{"directive", "package p\n\n//go:embed data.txt\nvar s string\n", "embed", true},
		{"directive-in-doc-group", "package p\n\n// S is text.\n//\n//go:embed data.txt\nvar s string\n", "embed", true},
		{"directive-far-from-decl", "package p\n\n//go:embed data.txt\n\nvar s string\n", "embed", true},
		// ast.ParseDirective, as go/build, splits the name at any space; cmd/compile
		// accepts only a space and ignores the tab form, so it is no build error and
		// the variable stays empty; the directive counts here as go/build counts it.
		{"directive-tab-before-args", "package p\n\n//go:embed\tdata.txt\nvar s string\n", "embed", true},
		{"directive-without-args", "package p\n\n//go:embed\nvar s string\n", "embed", true},
		{"indented-in-func", "package p\n\nfunc f() {\n\t//go:embed data.txt\n\tvar s string\n\t_ = s\n}\n", "embed", true},
		{"other-name", "package p\n\n//go:linkname f runtime.f\nfunc f()\n", "embed", false},
		{"name-prefix-only", "package p\n\n//go:embedded data.txt\nvar s string\n", "embed", false},
		{"other-tool", "package p\n\n//foo:embed data.txt\nvar s string\n", "embed", false},
		{"space-after-slashes", "package p\n\n// go:embed data.txt\nvar s string\n", "embed", false},
		{"prose-mention", "package p\n\n// S is read with //go:embed data.txt.\nvar s string\n", "embed", false},
		{"block-comment", "package p\n\n/*go:embed data.txt*/\nvar s string\n", "embed", false},
		{"no-comments", "package p\n\nvar s string\n", "embed", false},
		{"linkname", "package p\n\n//go:linkname f runtime.f\nfunc f()\n", "linkname", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := parser.ParseFile(token.NewFileSet(), "p.go", tt.src, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			if got := Go(tt.dir, f.Comments...); got != tt.want {
				t.Errorf("Go(%q) = %v, want %v", tt.dir, got, tt.want)
			}
		})
	}
	t.Run("no-groups", func(t *testing.T) {
		if Go("embed") {
			t.Error(`Go("embed") with no groups = true, want false`)
		}
	})
	t.Run("nil-group", func(t *testing.T) {
		if Go("embed", nil) {
			t.Error(`Go("embed", nil) = true, want false`)
		}
	})
}
