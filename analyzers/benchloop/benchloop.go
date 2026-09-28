package benchloop

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/scope"
)

const gate = "go1.24"

// Analyzer suggests for b.Loop() { ... } in place of a b.N loop.
var Analyzer = &analysis.Analyzer{
	Name: "benchloop",
	Doc:  "suggests b.Loop() for a benchmark loop over b.N (Go 1.24; no auto-fix, D7)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-benchloop",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !scope.IsTestFile(pass, f) || !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Benchmark") {
				continue
			}
			checkBenchmark(pass, fn)
		}
	}
	return nil, nil
}

func checkBenchmark(pass *analysis.Pass, fn *ast.FuncDecl) {
	b := benchParam(pass, fn)
	if b == nil || countBN(pass, fn.Body, b) != 1 || callsMethod(pass, fn.Body, b, "Loop") {
		return // conditions 2 and 5
	}
	for _, stmt := range fn.Body.List { // condition 1: directly in the body
		if loop, ok := bnLoop(pass, stmt, b); ok && !callsTimer(pass, loop, b) {
			pass.Reportf(stmt.Pos(), "%s.N loop lets the compiler drop the measured code and reruns setup; use for %s.Loop() { ... } (Go 1.24). It can skew nanosecond-scale benchmarks: suppress those with //nolint:tricorder // benchloop: <why>", b.Name(), b.Name())
		}
	}
}

// benchParam returns the benchmark's *testing.B parameter object.
func benchParam(pass *analysis.Pass, fn *ast.FuncDecl) types.Object {
	params := fn.Type.Params.List
	if len(params) != 1 || len(params[0].Names) != 1 {
		return nil
	}
	ptr, ok := pass.TypesInfo.TypeOf(params[0].Type).(*types.Pointer)
	if !ok {
		return nil
	}
	named, ok := ptr.Elem().(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "testing" || named.Obj().Name() != "B" {
		return nil
	}
	return pass.TypesInfo.Defs[params[0].Names[0]]
}

// isBN reports whether e is b.N for the benchmark parameter b.
func isBN(pass *analysis.Pass, e ast.Expr, b types.Object) bool {
	sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "N" {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && pass.TypesInfo.Uses[id] == b
}

func countBN(pass *analysis.Pass, body *ast.BlockStmt, b types.Object) int {
	n := 0
	ast.Inspect(body, func(node ast.Node) bool {
		if e, ok := node.(ast.Expr); ok && isBN(pass, e, b) {
			n++
			return false
		}
		return true
	})
	return n
}

// bnLoop recognizes condition 3's loop shapes, with an unused index, and
// returns the loop body.
func bnLoop(pass *analysis.Pass, stmt ast.Stmt, b types.Object) (*ast.BlockStmt, bool) {
	switch loop := stmt.(type) {
	case *ast.ForStmt:
		return bnFor(pass, loop, b)
	case *ast.RangeStmt:
		return bnRange(pass, loop, b)
	}
	return nil, false
}

// bnFor matches for i := 0; i < b.N; i++ with i unused in the body.
func bnFor(pass *analysis.Pass, loop *ast.ForStmt, b types.Object) (*ast.BlockStmt, bool) {
	cond, ok := loop.Cond.(*ast.BinaryExpr)
	if !ok || cond.Op != token.LSS || !isBN(pass, cond.Y, b) {
		return nil, false
	}
	i, ok := cond.X.(*ast.Ident)
	if !ok || !initsZero(loop.Init, i) || !incs(loop.Post, i) || usesObj(pass, loop.Body, pass.TypesInfo.Uses[i]) {
		return nil, false
	}
	return loop.Body, true
}

// bnRange matches for range b.N and for i := range b.N with i unused in the
// body; an assigned outer index (for i = range b.N) is not condition 3's shape.
func bnRange(pass *analysis.Pass, loop *ast.RangeStmt, b types.Object) (*ast.BlockStmt, bool) {
	if !isBN(pass, loop.X, b) || loop.Value != nil || (loop.Key != nil && loop.Tok != token.DEFINE) {
		return nil, false
	}
	if id, ok := loop.Key.(*ast.Ident); ok && id.Name != "_" && usesObj(pass, loop.Body, pass.TypesInfo.Defs[id]) {
		return nil, false
	}
	return loop.Body, true
}

func initsZero(init ast.Stmt, i *ast.Ident) bool {
	as, ok := init.(*ast.AssignStmt)
	if !ok || as.Tok != token.DEFINE || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return false
	}
	lhs, ok := as.Lhs[0].(*ast.Ident)
	lit, isLit := as.Rhs[0].(*ast.BasicLit)
	return ok && lhs.Name == i.Name && isLit && lit.Value == "0"
}

func incs(post ast.Stmt, i *ast.Ident) bool {
	inc, ok := post.(*ast.IncDecStmt)
	if !ok || inc.Tok != token.INC {
		return false
	}
	id, ok := inc.X.(*ast.Ident)
	return ok && id.Name == i.Name
}

func usesObj(pass *analysis.Pass, body *ast.BlockStmt, obj types.Object) bool {
	if obj == nil {
		return false
	}
	used := false
	ast.Inspect(body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && pass.TypesInfo.Uses[id] == obj {
			used = true
		}
		return !used
	})
	return used
}

// callsTimer implements condition 4 (golang/go#74967).
func callsTimer(pass *analysis.Pass, body *ast.BlockStmt, b types.Object) bool {
	return callsMethod(pass, body, b, "StopTimer") || callsMethod(pass, body, b, "StartTimer") || callsMethod(pass, body, b, "ResetTimer")
}

func callsMethod(pass *analysis.Pass, body *ast.BlockStmt, b types.Object, name string) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return !found
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == name {
			if id, ok := sel.X.(*ast.Ident); ok && pass.TypesInfo.Uses[id] == b {
				found = true
			}
		}
		return !found
	})
	return found
}
