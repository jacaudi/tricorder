package scope

import (
	"go/ast"
	"slices"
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
		if !tests && isTestFile(pass, f) {
			continue
		}
		files = append(files, f)
	}
	return files
}

// TestFiles returns the pass's _test.go files, generated files excluded.
func TestFiles(pass *analysis.Pass) []*ast.File {
	return slices.DeleteFunc(Files(pass, true), func(f *ast.File) bool { return !isTestFile(pass, f) })
}

// IsTestFilename reports whether name, a file name or path, ends in _test.go.
func IsTestFilename(name string) bool {
	return strings.HasSuffix(name, "_test.go")
}

// isTestFile reports whether f is a _test.go file.
func isTestFile(pass *analysis.Pass, f *ast.File) bool {
	return IsTestFilename(pass.Fset.Position(f.Package).Filename)
}
