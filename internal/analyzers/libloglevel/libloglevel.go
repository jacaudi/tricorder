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

// Analyzer reports slog logging at Info or above in library code.
var Analyzer = &analysis.Analyzer{
	Name: "libloglevel",
	Doc: `reports library code that logs at Info or above through slog

slog.Log / slog.LogAttrs / (*slog.Logger).Log / LogAttrs at a constant level ≥
slog.LevelInfo, and every use (a call, or a function or method value) of
slog's and *slog.Logger's Info, Warn and Error and their Context forms, in
library code: not package main, not in a cmd/ directory of its module
(wherever the repo is checked out), not _test.go

(go-standards §7)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-libloglevel",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" || underCmd(pass) {
		return nil, nil
	}
	report := func(e ast.Expr, level string) {
		pass.Reportf(e.Pos(), "library code logs at %s via %s; return the error, or log at Debug, and let the caller decide (go-standards §7)", level, exprident.Callee(e))
	}
	for _, f := range scope.Files(pass, false) {
		named := map[*ast.Ident]bool{} // a selector's Sel, already reported with it
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				if level, ok := infoLevel(pass.TypesInfo, n); ok {
					report(n.Fun, level)
				}
			case *ast.SelectorExpr:
				if level, ok := byName(pass.TypesInfo.Uses[n.Sel]); ok {
					report(n, level)
					named[n.Sel] = true
				}
			case *ast.Ident:
				if level, ok := byName(pass.TypesInfo.Uses[n]); ok && !named[n] {
					report(n, level)
				}
			}
			return true
		})
	}
	return nil, nil
}

// byName returns the level obj logs at when obj is one of slog's Info, Warn
// and Error functions or *slog.Logger methods, or its Context form: every
// use, a call or a function or method value, as forbidigo matched them.
func byName(obj types.Object) (string, bool) {
	fn, ok := obj.(*types.Func)
	if !ok {
		return "", false
	}
	name, ok := strings.CutPrefix(fn.FullName(), "log/slog.")
	if !ok {
		name, ok = strings.CutPrefix(fn.FullName(), "(*log/slog.Logger).")
	}
	switch level := strings.TrimSuffix(name, "Context"); level {
	case "Info", "Warn", "Error":
		return level, ok
	}
	return "", false
}

// underCmd reports whether the package is in a cmd directory of its module:
// a cmd segment in its import path below the module path, or anywhere in the
// import path when the module is unknown, wherever the repo is checked out.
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
