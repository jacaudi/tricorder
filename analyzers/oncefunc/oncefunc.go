package oncefunc

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
	"github.com/jacaudi/tricorder/internal/testident"
	"github.com/jacaudi/tricorder/internal/typeident"
)

const gate = "go1.21"

// Analyzer reports a package-level or local sync.Once that only guards one
// parameterless function, which sync.OnceFunc, OnceValue or OnceValues
// replaces.
var Analyzer = &analysis.Analyzer{
	Name: "oncefunc",
	Doc: `reports a sync.Once that only guards one function; use sync.OnceFunc, OnceValue or OnceValues

Package-level or local sync.Once that only guards one parameterless function →
sync.OnceFunc / OnceValue / OnceValues (no auto-fix). Not reported in _test.go
files, nor for a Do literal that can stop a test (it calls runtime.Goexit, or
uses a value of a testing type, or of an interface or type parameter with a
method that stops a test: FailNow, Fatal, Fatalf, SkipNow, Skip or Skipf, or a
method of package testing or testify's require reached through any value: an
embedded testing field, require.New(t), a suite's s.Require(); or a require
function called with any first argument, or testify's assert.FailNow /
FailNowf): the Once* functions turn runtime.Goexit into a panic. "Referenced
nowhere else in the package" sees test files only under golangci-lint's
run.tests: true, the default and this repo's config. Files excluded by build
tags are not loaded, so a reference to the Once or a result variable in such a
file is not seen; the rewrite then fails to compile on that platform, loudly

(Go 1.21)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-oncefunc",
	Run: run,
}

type checker struct {
	pass *analysis.Pass
	uses map[types.Object]int  // references to each object in the package
	zero map[types.Object]bool // variables declared as var x T, with no value
}

func run(pass *analysis.Pass) (any, error) {
	c := &checker{pass: pass, uses: map[types.Object]int{}, zero: map[types.Object]bool{}}
	for _, obj := range pass.TypesInfo.Uses {
		c.uses[obj]++
	}
	for _, f := range pass.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			if vs, ok := n.(*ast.ValueSpec); ok && len(vs.Values) == 0 {
				for _, name := range vs.Names {
					c.zero[pass.TypesInfo.Defs[name]] = true
				}
			}
			return true
		})
	}
	for _, f := range scope.Files(pass, false) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		var stack []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Recv == nil && n.Body != nil && replaceable(pass, n) {
					c.check(n.Type, n.Body, n.Name.Name, nil)
				}
			case *ast.FuncLit:
				if kept(stack[len(stack)-1]) {
					c.check(n.Type, n.Body, "the function literal", append(stack, n))
				}
			}
			stack = append(stack, n)
			return true
		})
	}
	return nil, nil
}

// replaceable reports whether a package-level variable can replace fn: fn is
// not init, not main in package main, and not generic, since a generic
// wrapper shares its Once across every instantiation.
func replaceable(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	name := fn.Name.Name
	return name != "init" && (name != "main" || pass.Pkg.Name() != "main") && fn.Type.TypeParams == nil
}

// kept reports whether parent keeps a function literal for later calls: the
// literal is assigned, declared or returned, not called at once, started or
// passed on.
func kept(parent ast.Node) bool {
	switch parent.(type) {
	case *ast.AssignStmt, *ast.ValueSpec, *ast.ReturnStmt:
		return true
	}
	return false
}

// check reports a wrapper function whose body is once.Do(func() { ... }),
// optionally followed by return of the variables the Do literal sets (design
// §6.2). stack is nil for a package-level function declaration; for a
// function literal it is the path from the file down to the literal.
func (c *checker) check(ftype *ast.FuncType, body *ast.BlockStmt, wrapper string, stack []ast.Node) {
	if ftype.Params.NumFields() != 0 || len(body.List) < 1 || len(body.List) > 2 {
		return
	}
	call, once := c.doCall(body.List[0])
	if call == nil || c.uses[once] != 1 || !c.owned(once, stack) || mayExit(c.pass.TypesInfo, call.Args[0]) {
		return
	}
	var results []string
	if len(body.List) == 2 {
		var ok bool
		if results, ok = c.memoized(ftype.Results, body.List[1], call.Args[0], stack); !ok {
			return
		}
	}
	if !objident.PackageAt(c.pass.Pkg, call.Pos(), "sync") {
		return
	}
	use := "sync.OnceFunc(func() { … })"
	switch len(results) {
	case 1:
		use = "sync.OnceValue(func() " + results[0] + " { … })"
	case 2:
		use = "sync.OnceValues(func() (" + strings.Join(results, ", ") + ") { … })"
	}
	c.pass.Reportf(call.Pos(), "sync.Once %s only guards %s; use %s, which re-panics on every call after a panic, where Once.Do returns silently, and turns runtime.Goexit (t.Fatal, t.Skip) into a panic (Go 1.21)", once.Name(), wrapper, use)
}

// mayExit reports whether the Do literal lit can call runtime.Goexit, which
// the Once functions turn into panic(nil): it calls runtime.Goexit, or any
// expression in it, a call result included, has a type that can stop a test
// (testident.CanStop), as t.Skip, s.T().Fatal and require.X(t, ...) do, or it
// calls a method of package testing or testify's require through any value
// (testident.StopsVia), as an embedded testing.TB, require.New(t) and a
// suite's s.Require() do.
func mayExit(info *types.Info, lit ast.Expr) bool {
	found := false
	ast.Inspect(lit, func(n ast.Node) bool {
		if found {
			return false
		}
		if e, ok := n.(ast.Expr); ok {
			call, isCall := e.(*ast.CallExpr)
			found = isCall && objident.PkgFunc(info, call, "runtime") == "Goexit" || testident.CanStop(info.TypeOf(e))
			if sel, isSel := e.(*ast.SelectorExpr); isSel && testident.StopsVia(info, sel) {
				found = true
			}
		}
		return !found
	})
	return found
}

// doCall returns the call and its Once when stmt is once.Do(func() { ... })
// on a variable, not a field or a pointer, of type sync.Once, whose one
// method is Do.
func (c *checker) doCall(stmt ast.Stmt) (*ast.CallExpr, *types.Var) {
	info := c.pass.TypesInfo
	es, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return nil, nil
	}
	call, ok := es.X.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return nil, nil
	}
	if _, lit := call.Args[0].(*ast.FuncLit); !lit {
		return nil, nil
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil, nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	once, ok := info.Uses[id].(*types.Var)
	if !ok || !typeident.Is(once.Type(), "sync", "Once") {
		return nil, nil
	}
	return call, once
}

// owned reports whether v, declared as var v T with no value (so not a
// field, a parameter or a := variable), lives where the wrapper does. A
// declaration (stack nil) can only reach package-level variables, and v is
// unexported. For a literal, v is a local, so declared outside the literal
// (the literal's own statements are the Do call and the return), and no loop
// or other function literal, or any goto in the function, between v's
// declaration and the literal can evaluate the literal more than once per v.
func (c *checker) owned(v *types.Var, stack []ast.Node) bool {
	if !c.zero[v] {
		return false
	}
	if len(stack) == 0 {
		return !v.Exported()
	}
	if v.Parent() == c.pass.Pkg.Scope() {
		return false
	}
	for _, n := range stack[:len(stack)-1] {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.FuncLit:
			if n.Pos() > v.Pos() {
				return false
			}
		}
	}
	for _, n := range stack {
		if body, ok := n.(*ast.BlockStmt); ok {
			if stmtident.HasGoto(body) {
				return false // a backward goto can evaluate the literal more than once
			}
			break
		}
	}
	return true
}

// memoized returns the wrapper's result types as written when stmt is return
// v or return v, e, with one unnamed result per variable, and each variable
// is owned by the wrapper, has its result's type, and is referenced only in
// the Do literal and this return. A variable is an identifier, so a valid
// return lists one per result.
func (c *checker) memoized(results *ast.FieldList, stmt ast.Stmt, lit ast.Expr, stack []ast.Node) ([]string, bool) {
	info := c.pass.TypesInfo
	ret, ok := stmt.(*ast.ReturnStmt)
	if !ok || len(ret.Results) == 0 || len(ret.Results) > 2 {
		return nil, false
	}
	var written []string
	for i, res := range ret.Results {
		field := results.List[i]
		id, ok := ast.Unparen(res).(*ast.Ident)
		if !ok || len(field.Names) != 0 {
			return nil, false
		}
		v, ok := info.Uses[id].(*types.Var)
		if !ok || !c.owned(v, stack) || !types.Identical(v.Type(), info.TypeOf(field.Type)) {
			return nil, false
		}
		inside := 0
		ast.Inspect(lit, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && info.Uses[id] == v {
				inside++
			}
			return true
		})
		if c.uses[v] != inside+1 {
			return nil, false
		}
		written = append(written, types.ExprString(field.Type))
	}
	return written, true
}
