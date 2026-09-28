package gover

import (
	"go/ast"
	"go/version"

	"golang.org/x/tools/go/analysis"
)

// FileAtLeast reports whether file's Go language version is at least gate.
// gate must be a bare language version such as "go1.26".
// A file with no recorded version, or an empty one, never passes: the
// analyzer stays silent rather than suggest an idiom the module may not
// support.
func FileAtLeast(pass *analysis.Pass, file *ast.File, gate string) bool {
	if pass.TypesInfo == nil {
		return false
	}
	fv, ok := pass.TypesInfo.FileVersions[file]
	if !ok {
		return false
	}
	return AtLeast(fv, gate)
}

// AtLeast reports whether the Go version fv is at least the language
// version gate. An empty fv never passes. Patch components of fv are
// ignored, so "go1.26.3" satisfies "go1.26".
func AtLeast(fv, gate string) bool {
	if fv == "" {
		return false
	}
	return version.Compare(version.Lang(fv), gate) >= 0
}
