package mustcall

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/dirident"
	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/panicident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports Must* calls and constant regexp compiles inside function
// bodies other than init, main in package main and Must* functions, and a
// package-level Must* initializer that reads files outside package main.
var Analyzer = &analysis.Analyzer{
	Name: "mustcall",
	Doc: `reports a Must* call or a constant regexp compile inside a function body, or a package-level Must* that reads files

Must* call, or regexp compile of a constant pattern, inside a function body
other than init, main in package main and Must* functions; four messages: a
call on runtime input is told to return the error; on input fixed at build
time (constants, //go:embed variables, text/template and html/template chains
of them), a chain that reads files (ParseFiles, ParseGlob) is told to embed
them or return the error, a compiled-in text/template or html/template Must to
move to a package-level var that callers only read or Execute, and any other
Must* to move to a package-level var unless it reads files or the environment
or its function changes the result. Outside package main, a Must* call in a
package-level var initializer whose fixed inputs read files is also reported:
it runs at package initialization, in the importer's working directory (Uber
style: Avoid init()); a function literal there is not walked. Not checked in
_test.go files, which are an allowed place

Call Must* at package initialization, in main or in tests.

(Google style: Must functions)`,
	URL: rulesurl.TR("mustcall"),
	Run: run,
}

type checker struct {
	pass     *analysis.Pass
	embedded map[types.Object]bool // package-level variables declared with //go:embed
}

func run(pass *analysis.Pass) (any, error) {
	c := &checker{pass: pass, embedded: embeddedVars(pass)}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.VAR && pass.Pkg.Name() != "main" {
				c.checkVars(gen)
				continue
			}
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || allowed(pass, fn) {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					c.check(fn.Name.Name, call)
				}
				return true
			})
		}
	}
	return nil, nil
}

// allowed reports whether fn is a place a Must* call belongs (design D155):
// init, main in package main, or a Must* function or method. Tests are the
// other place; run skips their files.
func allowed(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	name := fn.Name.Name
	if panicident.IsMust(name) {
		return true
	}
	return fn.Recv == nil && (name == "init" || name == "main" && pass.Pkg.Name() == "main")
}

// checkVars reports a Must* call in a package-level var initializer whose
// fixed inputs read files (D8): it runs at package initialization, in the
// importer's working directory (Uber style: Avoid init()). A function literal
// runs only when called, so its body is not walked.
func (c *checker) checkVars(gen *ast.GenDecl) {
	info := c.pass.TypesInfo
	for _, spec := range gen.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for _, v := range vs.Values {
			ast.Inspect(v, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					_, lit := n.(*ast.FuncLit)
					return !lit
				}
				callee, ok := typeutil.Callee(info, call).(*types.Func)
				if in := inputs(info, call); ok && panicident.IsMust(callee.Name()) && c.allFixed(in) && readsFiles(info, in) {
					c.pass.Reportf(call.Pos(), "%s reads files relative to the working directory at package initialization; embed them with //go:embed and parse them with template.ParseFS (go-standards §5.4)", exprident.Print(call))
				}
				return true
			})
		}
	}
}

// check reports call, inside the function named fn, when it compiles a
// constant regexp pattern or calls a Must* function or method.
func (c *checker) check(fn string, call *ast.CallExpr) {
	info := c.pass.TypesInfo
	switch objident.PkgFunc(info, call, "regexp") {
	case "Compile", "CompilePOSIX", "MustCompile", "MustCompilePOSIX":
		if !slices.ContainsFunc(call.Args, func(e ast.Expr) bool { return info.Types[e].Value == nil }) {
			c.pass.Reportf(call.Pos(), "%s compiles a constant pattern on every call to %s; compile it once in a package-level var (Google style: Must functions)", exprident.Print(call), fn)
			return
		}
	}
	callee, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || !panicident.IsMust(callee.Name()) {
		return
	}
	// The message classes, in the order the slice 5a.1 addendum §4.1 picks
	// them.
	in := inputs(info, call)
	switch {
	case len(in) == 0 || !c.allFixed(in):
		// Hoisting a call on runtime input would change what it computes:
		// every uuid.Must(uuid.NewV7()) in a package-level var is the same ID.
		c.pass.Reportf(call.Pos(), "%s can panic at run time inside %s; call the error-returning form and return the error (Google style: Must functions)", exprident.Print(call), fn)
	case readsFiles(info, in):
		c.pass.Reportf(call.Pos(), "%s reads files relative to the working directory inside %s; embed them with //go:embed and parse once with template.ParseFS in a package-level var that callers only read or Execute, or call the error-returning form and return the error (Google style: Must functions)", exprident.Print(call), fn)
	case templateFunc(callee):
		c.pass.Reportf(call.Pos(), "%s runs inside %s on input fixed at build time; build it once in a package-level var that callers only read or Execute, so a bad input fails at startup and in go test (Google style: Must functions)", exprident.Print(call), fn)
	default:
		c.pass.Reportf(call.Pos(), "%s runs inside %s on constant arguments; unless it reads files or the environment or %s changes the result, build it once in a package-level var so a bad input fails at startup and in go test; otherwise call the error-returning form and return the error (Google style: Must functions)", exprident.Print(call), fn, fn)
	}
}

// readsFiles reports whether the fixed inputs es call ParseFiles or ParseGlob
// of text/template or html/template, as a function or a method. Every call in
// a fixed input is part of the chain, except inside a constant expression such
// as an unsafe.Sizeof operand, which the fixed-input test never walks.
func readsFiles(info *types.Info, es []ast.Expr) bool {
	found := false
	for _, e := range es {
		ast.Inspect(e, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				fn, _ := typeutil.Callee(info, call).(*types.Func)
				found = found || templateFunc(fn) && (fn.Name() == "ParseFiles" || fn.Name() == "ParseGlob")
			}
			return !found
		})
	}
	return found
}

// templateFunc reports whether fn, which may be nil, is a function or method
// declared in text/template or html/template.
func templateFunc(fn *types.Func) bool {
	return fn != nil && fn.Pkg() != nil && (fn.Pkg().Path() == "text/template" || fn.Pkg().Path() == "html/template")
}

// inputs returns call's arguments, preceded by its receiver when call is a
// method call: the receiver is as much an input as the arguments.
func inputs(info *types.Info, call *ast.CallExpr) []ast.Expr {
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		if s, ok := info.Selections[sel]; ok && s.Kind() == types.MethodVal {
			return append([]ast.Expr{sel.X}, call.Args...)
		}
	}
	return call.Args
}

func (c *checker) allFixed(es []ast.Expr) bool {
	return !slices.ContainsFunc(es, func(e ast.Expr) bool { return !c.fixed(e) })
}

// fixed reports whether e is fixed at build time (design §6.5): a constant, a
// //go:embed variable, a call of a text/template or html/template function
// or method whose inputs are all fixed, or a FuncMap literal of package-level
// functions. Every other call and variable is runtime input.
func (c *checker) fixed(e ast.Expr) bool {
	info := c.pass.TypesInfo
	e = ast.Unparen(e)
	if info.Types[e].Value != nil {
		return true
	}
	switch e := e.(type) {
	case *ast.Ident:
		return c.embedded[info.Uses[e]]
	case *ast.CallExpr:
		fn, _ := typeutil.Callee(info, e).(*types.Func)
		return templateFunc(fn) && c.allFixed(inputs(info, e))
	case *ast.CompositeLit:
		// html/template.FuncMap is an alias of text/template's.
		return typeident.Is(info.TypeOf(e), "text/template", "FuncMap") && !slices.ContainsFunc(e.Elts, func(elt ast.Expr) bool { return !packageFunc(info, elt) })
	}
	return false
}

// packageFunc reports whether elt, an element of a FuncMap literal, maps a
// constant name to a package-level function.
func packageFunc(info *types.Info, elt ast.Expr) bool {
	kv, ok := elt.(*ast.KeyValueExpr)
	if !ok || info.Types[kv.Key].Value == nil {
		return false
	}
	var id *ast.Ident
	switch v := ast.Unparen(kv.Value).(type) {
	case *ast.Ident:
		id = v
	case *ast.SelectorExpr:
		id = v.Sel
	default:
		return false
	}
	fn, ok := info.Uses[id].(*types.Func)
	return ok && fn.Signature().Recv() == nil
}

// embeddedVars returns the package-level variables declared with a
// //go:embed directive, which sits in the doc comment of a var declaration
// without parentheses, or of the spec inside them.
func embeddedVars(pass *analysis.Pass) map[types.Object]bool {
	vars := map[types.Object]bool{}
	for _, f := range pass.Files {
		for _, decl := range f.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				doc := vs.Doc
				if !gen.Lparen.IsValid() {
					doc = gen.Doc
				}
				if dirident.Go("embed", doc) {
					for _, name := range vs.Names {
						vars[pass.TypesInfo.Defs[name]] = true
					}
				}
			}
		}
	}
	return vars
}
