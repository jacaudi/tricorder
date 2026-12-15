package errstrcmp

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
	"github.com/jacaudi/tricorder/internal/typeident"
	"github.com/jacaudi/tricorder/internal/varident"
)

const message = "error compared by its text; compare with errors.Is or errors.As against a sentinel or error type, which survives rewording (Google style: error structure). If the text is the contract under test, suppress with a reason"

// Analyzer reports an error distinguished by its Error() text.
var Analyzer = &analysis.Analyzer{
	Name: "errstrcmp",
	Doc: `reports an error compared by its Error() text; use errors.Is or errors.As

Error distinguished by its Error() text: an operand of ==/!=, a switch tag, or
the first argument of a strings matcher (either argument of
EqualFold/Compare), directly, through strings.ToLower/ToUpper/TrimSpace or one
:= variable; testify EqualError/ErrorContains and their …f forms,
Contains/NotContains with the error text as the container, Equal/NotEqual with
it as either value; _test.go files included

(Google style: error structure)`,
	URL: rulesurl.TR("errstrcmp"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv != nil && buildsText(fn.Name.Name) {
				continue
			}
			c := &checker{pass: pass, vars: map[*types.Var]*ast.CallExpr{}, reported: map[*ast.CallExpr]bool{}}
			c.check(decl)
		}
	}
	return nil, nil
}

// buildsText reports whether a method named name builds its receiver's text,
// where reading another error's text is the point: Error, String and Format.
func buildsText(name string) bool {
	switch name {
	case "Error", "String", "Format":
		return true
	}
	return false
}

type checker struct {
	pass     *analysis.Pass
	vars     map[*types.Var]*ast.CallExpr // := variables holding an error's text, by its Error() call
	reported map[*ast.CallExpr]bool
}

// check reports every use of an error's text as a comparison in decl.
func (c *checker) check(decl ast.Decl) {
	ast.PreorderStack(decl, nil, func(n ast.Node, stack []ast.Node) bool {
		if as, ok := n.(*ast.AssignStmt); ok && as.Tok == token.DEFINE {
			c.declare(as, stack)
		}
		return true
	})
	ast.Inspect(decl, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			if n.Op == token.EQL || n.Op == token.NEQ {
				c.report(c.text(n.X))
				c.report(c.text(n.Y))
			}
		case *ast.SwitchStmt:
			c.report(c.text(n.Tag))
		case *ast.CallExpr:
			c.call(n)
		}
		return true
	})
}

// declare records each variable as declares from an error's text, directly
// or through a strings fold, that the enclosing function never assigns again
// and whose address it never takes (varident.SoleValue).
func (c *checker) declare(as *ast.AssignStmt, stack []ast.Node) {
	if len(as.Lhs) != len(as.Rhs) {
		return
	}
	info := c.pass.TypesInfo
	body := enclosingBody(stack)
	for i, lhs := range as.Lhs {
		id, _ := lhs.(*ast.Ident) // the left of := is always identifiers
		v, ok := info.Defs[id].(*types.Var)
		if !ok {
			continue // _, or a variable := redeclares
		}
		// text without vars: the value is the text itself, so one variable,
		// never a chain of them.
		if call := text(info, as.Rhs[i], nil); call != nil && varident.SoleValue(info, body, v) == as.Rhs[i] {
			c.vars[v] = call
		}
	}
}

// enclosingBody returns the body of the innermost function in stack.
func enclosingBody(stack []ast.Node) *ast.BlockStmt {
	for _, n := range slices.Backward(stack) {
		switch fn := n.(type) {
		case *ast.FuncLit:
			return fn.Body
		case *ast.FuncDecl:
			return fn.Body
		}
	}
	return nil
}

// call reports a strings matcher whose first argument is an error's text,
// either argument for the symmetric EqualFold and Compare, and testify's
// assertions (see testify). The other matchers' second argument looks for the
// error's text inside other text, which does not tell errors apart.
func (c *checker) call(call *ast.CallExpr) {
	info := c.pass.TypesInfo
	switch objident.PkgFunc(info, call, "strings") {
	case "Contains", "ContainsAny", "HasPrefix", "HasSuffix", "Index":
		c.report(c.text(call.Args[0]))
		return
	case "EqualFold", "Compare":
		// One multi-value argument, EqualFold(texts()), is not an Error() call.
		for _, arg := range call.Args {
			c.report(c.text(arg))
		}
		return
	}
	c.testify(call)
}

// text returns the x.Error() call whose text e is, looking through the
// checker's variables.
func (c *checker) text(e ast.Expr) *ast.CallExpr {
	return text(c.pass.TypesInfo, e, c.vars)
}

// report reports at call once; call may be nil.
func (c *checker) report(call *ast.CallExpr) {
	if call == nil || c.reported[call] {
		return
	}
	c.reported[call] = true
	c.pass.Reportf(call.Pos(), message)
}

// text returns the x.Error() call whose text e is: the call itself, the call
// through strings.ToLower, ToUpper or TrimSpace, or a variable in vars. It
// returns nil for anything else, a nil e included.
func text(info *types.Info, e ast.Expr, vars map[*types.Var]*ast.CallExpr) *ast.CallExpr {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		v, _ := info.Uses[e].(*types.Var)
		return vars[v]
	case *ast.CallExpr:
		if errorCall(info, e) {
			return e
		}
		switch objident.PkgFunc(info, e, "strings") {
		case "ToLower", "ToUpper", "TrimSpace":
			return text(info, e.Args[0], vars)
		}
	}
	return nil
}

// errorCall reports whether call is x.Error() where the static type of x
// implements error, so the method is that type's Error() string, called
// through the error interface or not.
func errorCall(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}
	s := info.Selections[sel]
	return s != nil && s.Kind() == types.MethodVal && s.Obj().Name() == "Error" && typeident.ImplementsError(s.Recv())
}

// testify reports a testify assertion, an assert or require function or
// *Assertions method, that distinguishes an error by its text: EqualError and
// ErrorContains with their …f forms, whatever they are given; Contains and
// NotContains with an error's text as the container, not the needle; Equal and
// NotEqual with it as either value.
func (c *checker) testify(call *ast.CallExpr) {
	fn, ok := typeutil.Callee(c.pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil {
		return
	}
	switch fn.Pkg().Path() {
	case testident.AssertPath, testident.RequirePath:
	default:
		return
	}
	first, n := 1, 0 // the functions' first argument is t; the methods have none
	if fn.Signature().Recv() != nil {
		first = 0
	}
	switch fn.Name() {
	case "EqualError", "EqualErrorf", "ErrorContains", "ErrorContainsf":
		c.report(call)
		return
	case "Contains", "Containsf", "NotContains", "NotContainsf":
		n = 1
	case "Equal", "Equalf", "NotEqual", "NotEqualf":
		n = 2
	}
	// One multi-value argument may stand for all of them, and is no Error() call.
	last := min(first+n, len(call.Args))
	for _, arg := range call.Args[min(first, last):last] {
		c.report(c.text(arg))
	}
}
