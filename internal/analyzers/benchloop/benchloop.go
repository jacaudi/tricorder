package benchloop

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)

const gate = "go1.24"

// Analyzer suggests for b.Loop() { ... } in place of a b.N loop.
var Analyzer = &analysis.Analyzer{
	Name: "benchloop",
	Doc: `suggests b.Loop() for a benchmark loop over b.N

Suggest for b.Loop() over a b.N loop (no auto-fix)

(Go 1.24; no auto-fix, D7)`,
	URL: rulesurl.TR("benchloop"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		if !gover.FileAtLeast(pass, f, gate) {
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
	if b == nil || callsMethod(pass, fn.Body, b, "Loop") {
		return // condition 5
	}
	for _, stmt := range fn.Body.List { // condition 1: directly in the body
		if loop, ok := bnLoop(pass, stmt, b); ok && onlyAfter(pass, fn.Body, b, stmt) && !callsTimer(pass, loop, b) {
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
	if !testident.IsPtr(pass.TypesInfo.TypeOf(params[0].Type), testident.B) {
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

// onlyAfter implements condition 2 (D142). The loop's own header b.N is the
// only b.N inside loop (2a: under b.Loop, b.N is 0 there); no b.N comes before
// loop (2b: before the first Loop call it is not the iteration count); and no
// b.N after loop bounds another for or range statement (2c: Loop stops the
// timer when it returns false, so that loop would run unmeasured). Any other
// b.N after loop is allowed: once Loop returns false, b.N holds the total
// iteration count (go doc testing.B.Loop). Function literals are searched too.
func onlyAfter(pass *analysis.Pass, body *ast.BlockStmt, b types.Object, loop ast.Stmt) bool {
	inside := 0
	ok := true
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ForStmt:
			if n != loop && mentionsBN(pass, b, n.Init, n.Cond, n.Post) {
				ok = false
			}
		case *ast.RangeStmt:
			if n != loop && mentionsBN(pass, b, n.X) {
				ok = false
			}
		case ast.Expr:
			if isBN(pass, n, b) {
				switch {
				case n.Pos() < loop.Pos():
					ok = false
				case n.Pos() < loop.End():
					inside++
				}
				return false
			}
		}
		return ok
	})
	return ok && inside == 1
}

// mentionsBN reports whether any of the non-nil nodes contains b.N.
func mentionsBN(pass *analysis.Pass, b types.Object, nodes ...ast.Node) bool {
	found := false
	for _, node := range nodes {
		if node == nil { // a for statement's absent init, condition or post
			continue
		}
		ast.Inspect(node, func(n ast.Node) bool {
			if e, ok := n.(ast.Expr); ok && isBN(pass, e, b) {
				found = true
			}
			return !found
		})
	}
	return found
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
