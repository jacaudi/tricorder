package libloglevel

import (
	"go/ast"
	"go/constant"
	"go/types"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports slog Log and LogAttrs calls at a constant level of Info or
// above in library code.
var Analyzer = &analysis.Analyzer{
	Name: "libloglevel",
	Doc: `reports library code that logs at Info or above through slog's Log or LogAttrs

slog.Log / slog.LogAttrs / (*slog.Logger).Log / LogAttrs at a constant level ≥
slog.LevelInfo in library code: not package main, not in a cmd/ directory of
its module (forbidigo's boundary for the same rule, wherever the repo is
checked out), not _test.go

(go-standards §7)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-libloglevel",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" || underCmd(pass) {
		return nil, nil
	}
	for _, f := range scope.Files(pass, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if level, ok := infoLevel(pass.TypesInfo, call); ok {
					pass.Reportf(call.Pos(), "library code logs at %s via %s; return the error, or log at Debug, and let the caller decide (go-standards §7)", level, exprident.Print(call.Fun))
				}
			}
			return true
		})
	}
	return nil, nil
}

// underCmd reports whether the package is in a cmd directory of its module:
// a cmd segment in its import path below the module path, or anywhere in the
// import path when the module is unknown. For a module at the repo root this
// is forbidigo's (^|/)cmd/ exclusion for the same rule (GS-27), which
// golangci-lint applies to repo-relative paths, wherever the repo is checked
// out.
func underCmd(pass *analysis.Pass) bool {
	path := pass.Pkg.Path()
	if m := pass.Module; m != nil {
		if path == m.Path {
			path = ""
		}
		path = strings.TrimPrefix(path, m.Path+"/")
	}
	return slices.Contains(strings.Split(path, "/"), "cmd")
}

// infoLevel returns the level call logs at, printed as Info, Warn, Error or
// the number, when call is slog.Log, slog.LogAttrs, (*slog.Logger).Log or
// (*slog.Logger).LogAttrs with a constant level of slog.LevelInfo or above.
func infoLevel(info *types.Info, call *ast.CallExpr) (string, bool) {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || len(call.Args) < 2 {
		return "", false
	}
	switch fn.FullName() {
	case "log/slog.Log", "log/slog.LogAttrs", "(*log/slog.Logger).Log", "(*log/slog.Logger).LogAttrs":
	default:
		return "", false
	}
	v := info.Types[call.Args[1]].Value
	if v == nil {
		return "", false
	}
	n, ok := constant.Int64Val(constant.ToInt(v))
	if !ok || n < int64(slog.LevelInfo) {
		return "", false
	}
	switch n {
	case int64(slog.LevelInfo):
		return "Info", true
	case int64(slog.LevelWarn):
		return "Warn", true
	case int64(slog.LevelError):
		return "Error", true
	}
	return strconv.FormatInt(n, 10), true
}
