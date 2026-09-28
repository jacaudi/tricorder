package scope

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Files returns the pass's files an analyzer should inspect. Generated
// files are always excluded. Files ending in _test.go are included only
// when tests is true.
func Files(pass *analysis.Pass, tests bool) []*ast.File {
	files := make([]*ast.File, 0, len(pass.Files))
	for _, f := range pass.Files {
		if ast.IsGenerated(f) {
			continue
		}
		if !tests && IsTestFile(pass, f) {
			continue
		}
		files = append(files, f)
	}
	return files
}

// IsTestFile reports whether f is a _test.go file.
func IsTestFile(pass *analysis.Pass, f *ast.File) bool {
	return strings.HasSuffix(pass.Fset.Position(f.Package).Filename, "_test.go")
}
