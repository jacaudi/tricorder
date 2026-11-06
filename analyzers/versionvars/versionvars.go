package versionvars

import (
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a main package that lacks a package-level version,
// commit or date variable.
var Analyzer = &analysis.Analyzer{
	Name: "versionvars",
	Doc: `reports a main package that does not declare the version, commit and date variables

main package without package-level version, commit and date variables (outside
examples/, tools/, hack/, internal/)

The variables are for -ldflags -X injection.

(go-standards §9.2)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-versionvars",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() != "main" || exempt(pass.Pkg.Path()) {
		return nil, nil
	}
	mainName, declared := scan(scope.Files(pass, false))
	if mainName == nil {
		return nil, nil
	}
	names := []string{"version", "commit", "date"}
	var missing []string
	for _, name := range names {
		if !declared[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		pass.Reportf(mainName.Pos(), "main package lacks %s (of %s); declare them for -ldflags -X injection (go-standards §9.2)", strings.Join(missing, ", "), strings.Join(names, ", "))
	}
	return nil, nil
}

// scan returns the name of func main and the names of the package-level
// variables declared in files.
func scan(files []*ast.File) (*ast.Ident, map[string]bool) {
	var mainName *ast.Ident
	declared := make(map[string]bool)
	for _, f := range files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.Name == "main" {
					mainName = d.Name
				}
			case *ast.GenDecl:
				if d.Tok != token.VAR {
					continue
				}
				for _, spec := range d.Specs {
					if vs, ok := spec.(*ast.ValueSpec); ok {
						for _, name := range vs.Names {
							declared[name.Name] = true
						}
					}
				}
			}
		}
	}
	return mainName, declared
}

// exempt reports whether path, the module path included, has an element
// examples, tools, hack or internal: example programs, generators and
// helpers, not released binaries.
func exempt(path string) bool {
	for elem := range strings.SplitSeq(path, "/") {
		switch elem {
		case "examples", "tools", "hack", "internal":
			return true
		}
	}
	return false
}
