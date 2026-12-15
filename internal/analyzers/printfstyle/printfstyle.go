package printfstyle

import (
	"errors"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/printf"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/printident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/varident"
)

// Analyzer reports a hand-quoted %s in a human-output call, a format held in
// a variable that could be const, and a printf call with nothing to format
// whose callee has a non-f sibling.
var Analyzer = &analysis.Analyzer{
	Name: "printfstyle",
	Doc: `reports '%s' or "%s" in a printf call where %q fits, a constant format held in a variable, and a printf call with nothing to format

Call that printf's analyzer classifies as a print or printf function, wrappers
in any package included, whose signature fits (a final ...any, after a string
format for printf kinds); spread calls skipped. (1) A constant format
containing '%s' or "%s" whose operand is a string, a []byte, or has an Error
or String method (%q prints other operands differently), outside fmt.Sprintf
and fmt.Appendf (their output may feed SQL or a shell; D191), once per call,
naming the first such form; '%v'/"%v" not reported. (2) A printf-kind call
with operands whose format is a local variable whose one assignment is its
declaration's constant string, or an unexported package-level variable
declared with a constant string that no file of the package assigns,
increments, ranges into or addresses, once per variable at its declaration →
const; formats from parameters, fields, exported variables and calls not
reported. (3) A string-literal format with no % and no operands, or the
constant "%v" with one operand, in a call that is not Errorf-kind (C08) nor
fmt.Sprintf (S1039, perfsprint), whose callee has a non-f sibling (Printf →
Print, looked up on the receiver's type or in the callee's package) taking the
callee's parameters without the format; a literal ending in \n only for fmt
and log callees; callees with explicit type arguments skipped. _test.go files
included. Known false positives (D153): a human-output call whose text is a
protocol or another language's literal (log.Printf("SET x='%s'", v)); a
wrapper sibling that formats differently from its f form; "%v" on a testing
callee whose operand's text ends in \n; an unexported package-level format
variable reassigned only in a _test.go file; suppress with //nolint:tricorder
// printfstyle: <why>. Known miss: a call through a local func-literal wrapper
(logf := func(format string, args ...any) {…}), which printf's Result cannot be
asked about (it classifies *types.Func only)

(Google style: use %q; Uber: format strings outside Printf; Google style:
logging)`,
	URL:      rulesurl.TR("printfstyle"),
	Requires: []*analysis.Analyzer{printf.Analyzer},
	Run:      run,
}

// checker holds what a pass has found across calls: the variables already
// reported, and the unexported package-level variables that hold a constant
// string and are never written, computed at the first call that needs them.
type checker struct {
	pass     *analysis.Pass
	reported map[*types.Var]bool
	pkgVars  map[*types.Var]bool
}

func run(pass *analysis.Pass) (any, error) {
	res, ok := pass.ResultOf[printf.Analyzer].(*printf.Result)
	if !ok {
		return nil, errors.New("printf analyzer result missing")
	}
	c := &checker{pass: pass, reported: map[*types.Var]bool{}}
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			var body *ast.BlockStmt
			if fn, ok := decl.(*ast.FuncDecl); ok {
				body = fn.Body
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if pc, ok := printident.Split(pass.TypesInfo, res, call); ok && !pc.Spread && pc.Format != nil {
					c.quoting(call, pc)
					c.constVar(body, pc)
					c.nothing(call, pc)
				}
				return true
			})
		}
	}
	return nil, nil
}

// quoting reports a constant format with '%s' or "%s" whose operand %q
// prints as the same text quoted, in a call other than fmt.Sprintf and
// fmt.Appendf, whose output often feeds SQL, a shell or JavaScript, where %q
// would be wrong (D191). It names the first such form.
func (c *checker) quoting(call *ast.CallExpr, pc printident.Call) {
	info := c.pass.TypesInfo
	if name := objident.PkgFunc(info, call, "fmt"); name == "Sprintf" || name == "Appendf" {
		return
	}
	format, ok := constident.String(info, pc.Format)
	if !ok {
		return
	}
	verbs, ok := printident.Verbs(format, len(pc.Operands))
	if !ok {
		return
	}
	for _, v := range verbs {
		if v.R != 's' || v.End < 3 || v.End >= len(format) {
			continue
		}
		form := format[v.End-3 : v.End+1]
		if (form == "'%s'" || form == `"%s"`) && printsText(info.TypeOf(pc.Operands[v.Arg])) {
			c.pass.Reportf(call.Pos(), "%s quotes the value by hand; use %%q, which adds double quotes and Go escapes, so an empty or control-character value stays visible (Google style: use %%q)", form)
			return
		}
	}
}

// printsText reports whether %s and %q print a t value as the same text,
// unquoted and quoted: t's underlying type is string or []byte, or its
// method set has Error or String. For any other operand, such as a []string
// or an any, %q prints something else (D191). A type with a Format method
// prints through it for both verbs.
func printsText(t types.Type) bool {
	if types.NewMethodSet(t).Lookup(nil, "Format") != nil {
		return false
	}
	if b, ok := t.Underlying().(*types.Basic); ok && b.Info()&types.IsString != 0 {
		return true
	}
	if types.Identical(t.Underlying(), types.NewSlice(types.Typ[types.Byte])) {
		return true
	}
	return printident.TextMethod(t) != ""
}

// constVar reports, once at its declaration, a variable that holds the
// format of a call with operands and could be const: a local whose only
// assignment is its declaration's constant string, or an unexported
// package-level variable declared with a constant string and never written.
// body is the enclosing function declaration's body, nil outside one.
func (c *checker) constVar(body *ast.BlockStmt, pc printident.Call) {
	info := c.pass.TypesInfo
	id, ok := ast.Unparen(pc.Format).(*ast.Ident)
	if !ok || len(pc.Operands) == 0 {
		return
	}
	v, ok := info.Uses[id].(*types.Var)
	if !ok || c.reported[v] {
		return
	}
	if v.Parent() == c.pass.Pkg.Scope() {
		if !c.constPkgVars()[v] {
			return
		}
	} else if body == nil || !constLocal(info, body, v) {
		return
	}
	c.reported[v] = true
	c.pass.Reportf(v.Pos(), "%s holds a constant format string; declare it const so go vet can check the format against its arguments (Uber: format strings outside Printf)", v.Name())
}

// constLocal reports whether the only assignment to the local v in body is
// its declaration's initializer, and that is a constant string.
func constLocal(info *types.Info, body *ast.BlockStmt, v *types.Var) bool {
	init := initializer(info, body, v)
	if _, ok := constident.String(info, init); !ok {
		return false
	}
	return varident.SoleValue(info, body, v) == init
}

// initializer returns the expression that v's declaration in body assigns
// to v, or nil when body does not declare v or declares it without one.
func initializer(info *types.Info, body *ast.BlockStmt, v *types.Var) ast.Expr {
	var init ast.Expr
	ast.Inspect(body, func(n ast.Node) bool {
		var names, values []ast.Expr
		switch n := n.(type) {
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE {
				return init == nil
			}
			names, values = n.Lhs, n.Rhs
		case *ast.ValueSpec:
			for _, name := range n.Names {
				names = append(names, name)
			}
			values = n.Values
		}
		if len(names) == len(values) {
			for i, name := range names {
				if id, ok := name.(*ast.Ident); ok && info.Defs[id] == v {
					init = values[i]
				}
			}
		}
		return init == nil
	})
	return init
}

// constPkgVars returns the unexported package-level variables declared with
// a constant string that no file of the pass assigns, increments, ranges
// into or takes the address of.
func (c *checker) constPkgVars() map[*types.Var]bool {
	if c.pkgVars != nil {
		return c.pkgVars
	}
	info := c.pass.TypesInfo
	c.pkgVars = constStrings(info, c.pass.Files)
	for _, f := range c.pass.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			for _, e := range written(n) {
				if id, ok := ast.Unparen(e).(*ast.Ident); ok {
					if v, ok := info.Uses[id].(*types.Var); ok {
						delete(c.pkgVars, v)
					}
				}
			}
			return true
		})
	}
	return c.pkgVars
}

// constStrings returns the unexported package-level variables of files
// declared with a constant string.
func constStrings(info *types.Info, files []*ast.File) map[*types.Var]bool {
	vars := map[*types.Var]bool{}
	for _, f := range files {
		for _, decl := range f.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok || len(vs.Names) != len(vs.Values) {
					continue
				}
				for i, name := range vs.Names {
					v, ok := info.Defs[name].(*types.Var)
					if _, isConst := constident.String(info, vs.Values[i]); ok && isConst && !v.Exported() {
						vars[v] = true
					}
				}
			}
		}
	}
	return vars
}

// written returns the expressions n assigns, increments, ranges into or
// takes the address of. A range clause's omitted key or value is nil.
func written(n ast.Node) []ast.Expr {
	switch n := n.(type) {
	case *ast.AssignStmt:
		return n.Lhs
	case *ast.IncDecStmt:
		return []ast.Expr{n.X}
	case *ast.RangeStmt:
		return []ast.Expr{n.Key, n.Value}
	case *ast.UnaryExpr:
		if n.Op == token.AND {
			return []ast.Expr{n.X}
		}
	}
	return nil
}

// nothing reports a call, not Errorf-kind and not fmt.Sprintf, whose callee
// has a non-f sibling, when it has nothing to format, or formats exactly one
// operand with "%v".
func (c *checker) nothing(call *ast.CallExpr, pc printident.Call) {
	info := c.pass.TypesInfo
	if pc.Kind == printf.KindErrorf {
		return
	}
	if name := objident.PkgFunc(info, call, "fmt"); name == "Errorf" || name == "Sprintf" {
		return
	}
	format, ok := constident.String(info, pc.Format)
	if !ok || !hasSibling(info, call, pc.Fn) {
		return
	}
	callee := exprident.Callee(ast.Unparen(call.Fun))
	sibling := strings.TrimSuffix(callee, "f")
	_, lit := ast.Unparen(pc.Format).(*ast.BasicLit)
	switch {
	case lit && len(pc.Operands) == 0 && !strings.Contains(format, "%") && (stdPrinter(pc.Fn) || !strings.HasSuffix(format, "\n")):
		c.pass.Reportf(call.Pos(), "%s has nothing to format; call %s instead (Google style: logging)", callee, sibling)
	case format == "%v" && len(pc.Operands) == 1:
		var args []string
		for _, arg := range append(pc.Leading, pc.Operands[0]) {
			args = append(args, exprident.Print(arg))
		}
		c.pass.Reportf(call.Pos(), `%s formats one operand with "%%v"; call %s(%s) instead (Google style: logging)`, callee, sibling, strings.Join(args, ", "))
	}
}

// stdPrinter reports whether fn is a function or method of package fmt or
// log, whose non-f siblings print a text that ends in a newline as the f form
// does. The testing siblings format with Sprintln and trim one newline, so
// the text would gain a blank line; other siblings are unknown.
func stdPrinter(fn *types.Func) bool {
	return fn.Pkg() != nil && (fn.Pkg().Path() == "fmt" || fn.Pkg().Path() == "log")
}

// hasSibling reports whether fn, the callee of call, has a non-f sibling: a
// function or method named fn's name without its final f (Printf, Print)
// whose parameters are fn's with the format removed. A method sibling is
// looked up on the type of call's receiver expression, so a method of an
// outer type counts; a function sibling, in fn's package. A call with
// explicit type arguments has none.
func hasSibling(info *types.Info, call *ast.CallExpr, fn *types.Func) bool {
	name, ok := strings.CutSuffix(fn.Name(), "f")
	if !ok {
		return false
	}
	var obj types.Object
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.SelectorExpr:
		if fn.Signature().Recv() != nil {
			obj, _, _ = types.LookupFieldOrMethod(info.TypeOf(fun.X), info.Types[fun.X].Addressable(), fn.Pkg(), name)
		} else {
			obj = fn.Pkg().Scope().Lookup(name)
		}
	case *ast.Ident:
		obj = fn.Pkg().Scope().Lookup(name)
	}
	sib, ok := obj.(*types.Func)
	if !ok || !sib.Signature().Variadic() {
		return false
	}
	// fn's parameters end in format string, args ...any, which printident
	// checked; the sibling's must be fn's leading ones and then args.
	fp, sp := fn.Signature().Params(), sib.Signature().Params()
	if sp.Len() != fp.Len()-1 {
		return false
	}
	for i := range sp.Len() {
		j := i
		if i == sp.Len()-1 {
			j = fp.Len() - 1
		}
		if !types.Identical(sp.At(i).Type(), fp.At(j).Type()) {
			return false
		}
	}
	return true
}
