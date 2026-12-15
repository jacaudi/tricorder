package testrelpath

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)

// Analyzer reports tests that write to a constant relative path.
var Analyzer = &analysis.Analyzer{
	Name: "testrelpath",
	Doc: `reports a test that writes to a constant relative path outside testdata instead of a t.TempDir() directory

(go-standards §8.1)`,
	URL: rulesurl.TR("testrelpath"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		for _, decl := range f.Decls {
			// After t.Chdir a relative path lands in a directory the test
			// owns, so a function that calls it is not checked.
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil && callsChdir(pass, fd.Body) {
				continue
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					checkCall(pass, call)
				}
				return true
			})
		}
	}
	return nil, nil
}

// callsChdir reports whether body, nested function literals included, calls
// Chdir on a testing.T, testing.B, testing.F or testing.TB.
func callsChdir(pass *analysis.Pass, body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if recv, name := testident.Method(pass.TypesInfo, call); recv != "" && name == "Chdir" {
				found = true
			}
		}
		return !found
	})
	return found
}

// checkCall reports each path argument of call, a write through a
// package-level function of package os, that is a constant relative path
// outside testdata. A method of the same name, such as (*os.Root).Create, is
// not checked.
func checkCall(pass *analysis.Pass, call *ast.CallExpr) {
	name := objident.PkgFunc(pass.TypesInfo, call, "os")
	args := pathArgs(name)
	if args == nil {
		return // not one of the checked package-level functions of package os
	}
	// The callee, a function since PkgFunc named it, gives the parameter
	// count and, for OpenFile, the analyzed program's package os. A call
	// that passes a multi-value result, os.Rename(pair()), has fewer
	// arguments than parameters, and none of them is a constant path.
	fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if len(call.Args) != fn.Signature().Params().Len() {
		return
	}
	if name == "OpenFile" && !opensForWriting(pass.TypesInfo, fn.Pkg(), call.Args[1]) {
		return
	}
	for _, i := range args {
		if p, ok := relativePath(pass.TypesInfo, call.Args[i]); ok {
			pass.Reportf(call.Args[i].Pos(), "test writes to relative path %q; use t.TempDir() (go-standards §8.1)", p)
		}
	}
}

// pathArgs returns the indexes of the arguments that name a path the os
// function writes to: the link for Symlink, both paths for Rename.
func pathArgs(name string) []int {
	switch name {
	case "WriteFile", "Create", "Mkdir", "MkdirAll", "Remove", "RemoveAll", "OpenFile":
		return []int{0}
	case "Rename":
		return []int{0, 1}
	case "Symlink":
		return []int{1}
	default:
		return nil
	}
}

// opensForWriting reports whether flag is a constant that includes a flag
// that opens a file for writing or creates it. The flag values are read from
// the analyzed program's package os, because they differ between operating
// systems.
func opensForWriting(info *types.Info, osPkg *types.Package, flag ast.Expr) bool {
	value := info.Types[flag].Value
	if value == nil {
		return false
	}
	for _, name := range []string{"O_WRONLY", "O_RDWR", "O_CREATE", "O_APPEND", "O_TRUNC"} {
		c, ok := osPkg.Scope().Lookup(name).(*types.Const)
		if ok && constant.Sign(constant.BinaryOp(value, token.AND, c.Val())) != 0 {
			return true
		}
	}
	return false
}

// relativePath returns the path arg denotes when it is a constant string, or
// a filepath.Join or path.Join of constant strings, that is relative and
// does not start in testdata.
func relativePath(info *types.Info, arg ast.Expr) (string, bool) {
	p, ok := constident.String(info, arg)
	if !ok {
		p, ok = joined(info, arg)
	}
	if !ok {
		return "", false
	}
	clean := filepath.Clean(filepath.FromSlash(p))
	if filepath.IsAbs(clean) {
		return "", false
	}
	if first, _, _ := strings.Cut(clean, string(filepath.Separator)); first == "testdata" {
		return "", false
	}
	return p, true
}

// joined returns the result of arg when it is a filepath.Join or path.Join
// call whose arguments are all constant strings.
func joined(info *types.Info, arg ast.Expr) (string, bool) {
	call, ok := ast.Unparen(arg).(*ast.CallExpr)
	if !ok {
		return "", false
	}
	var join func(...string) string
	switch {
	case objident.PkgFunc(info, call, "path/filepath") == "Join":
		join = filepath.Join
	case objident.PkgFunc(info, call, "path") == "Join":
		join = path.Join
	default:
		return "", false
	}
	elems := make([]string, 0, len(call.Args))
	for _, a := range call.Args {
		s, ok := constident.String(info, a)
		if !ok {
			return "", false
		}
		elems = append(elems, s)
	}
	return join(elems...), true
}
