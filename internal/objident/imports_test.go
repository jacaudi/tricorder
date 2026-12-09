package objident

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strconv"
	"testing"
)

// TestImportNameAndRenamed covers D207's definition of a rename: an import
// that binds a name differing from the imported package's own. A default name,
// an alias equal to the package's name, _ and . are not renames.
func TestImportNameAndRenamed(t *testing.T) {
	const src = `package p

import (
	_ "embed"
	"fmt"
	ostr "os"
	. "strings"
	sync "sync"
)

var _ = fmt.Sprint
var _ = ostr.Args
var _ = sync.NewCond
var _ = Contains
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "a.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{}}
	if _, err := (&types.Config{Importer: importer.Default()}).Check("p", fset, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		path        string
		wantName    string // "" when the import binds no name
		wantRenamed bool
	}{
		{"embed", "", false},
		{"fmt", "fmt", false},
		{"os", "ostr", true},
		{"strings", "", false},
		{"sync", "sync", false},
	}
	if len(f.Imports) != len(tests) {
		t.Fatalf("source has %d imports, table has %d rows", len(f.Imports), len(tests))
	}
	for i, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			s := f.Imports[i]
			got, err := strconv.Unquote(s.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.path {
				t.Fatalf("import %d is %s, want %s", i, got, tt.path)
			}
			pn := ImportName(info, s)
			if gotName := nameOf(pn); gotName != tt.wantName {
				t.Fatalf("ImportName(%s) = %q, want %q", tt.path, gotName, tt.wantName)
			}
			if pn == nil {
				return
			}
			if got := Renamed(pn); got != tt.wantRenamed {
				t.Errorf("Renamed(%s) = %v, want %v", tt.path, got, tt.wantRenamed)
			}
		})
	}
}

// nameOf returns the local name pn binds, or "" for a nil pn.
func nameOf(pn *types.PkgName) string {
	if pn == nil {
		return ""
	}
	return pn.Name()
}
