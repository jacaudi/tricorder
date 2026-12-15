package boolassert

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)

const isPath = "github.com/matryer/is"

// Analyzer reports a bool assertion whose argument hides the value that
// failed.
var Analyzer = &analysis.Analyzer{
	Name: "boolassert",
	Doc: `reports a bool assertion whose argument hides the value that failed

matryer/is's True, and testify's assert.True and require.True (function or
*Assertions method), given an == comparison, a != comparison of two
non-constant operands, strings.Contains, strings.HasPrefix,
strings.HasSuffix or slices.Contains (negated or not), or an && condition:
the failure prints only the source text or "Should be true" ("Should be
false"), never the value. testify's assert.False and require.False are
checked as True of the negated argument: False(a == b) as True(a != b),
False(a != b) as True(a == b), False(strings.Contains(…)) as
True(!strings.Contains(…)); a False of an && or || is allowed. The advice
names the assertion that prints it: Equal, NotEqual, Contains or
NotContains, an if that calls t.Fatalf for matryer/is (is.New stops at the
first failure, and t.Fatalf keeps that), testify's True or False with a
message for HasPrefix and HasSuffix, and one assertion per condition for
&& (for testify's assert, which does not stop, a require per condition or
the later ones nested in if assert.True(t, first) { … }, since a later
condition may rely on an earlier one: err != nil && err.Error() …; for
matryer/is, safe with is.New, which stops, not is.NewRelaxed). Equal,
NotEqual and Contains compare with reflect.DeepEqual, which is == only for
numbers, strings and bools, so a comparison or slices.Contains of other
operands (a pointer, interface or struct) is reported only where the
advice is matryer/is's if, which keeps the comparison. They also take
any, so with a constant operand (n64 == 5, slices.Contains(kinds, "a"))
the advice is the whole call with the constant converted to its type where
an untyped constant's default type differs (a rune constant's is rune),
and always for a constant expression such as 'w'+1:
assert.Equal(t, int64(5), n64), assert.Contains(t, kinds, Kind("a")). The
type is named through the import name the file uses, alias included; where
the file cannot name it (its package is not imported there, or it is
unexported and of another package) the advice is Equal or Contains with
the constant converted, without the whole call. Allowed:
a named bool, a call with no compared value, a != against a constant or
nil (its failure shows the value), other comparisons, ||, and a testify
True or False given a message. Also reports matryer/is's True whose
argument's source text has a %: matryer/is uses that text as a format
string and prints it garbled (matryer/is#63, open). Checks _test.go files
only.

(Go code review: useful test failures)`,
	URL: rulesurl.TR("boolassert"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				check(pass, f, call)
			}
			return true
		})
	}
	return nil, nil
}

// check reports call when it is a bool assertion that hides its value, or
// a matryer/is True whose argument has a %.
func check(pass *analysis.Pass, file *ast.File, call *ast.CallExpr) {
	arg, is, ok := boolArg(pass.TypesInfo, call)
	if !ok {
		return
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr) // boolArg resolved a selector
	name := exprident.Callee(call.Fun)
	a := assertion{x: exprident.Print(sel.X), is: is, pkg: pass.Pkg, imports: map[string]string{}}
	for _, spec := range file.Imports {
		if pn := objident.ImportName(pass.TypesInfo, spec); pn != nil {
			a.imports[pn.Imported().Path()] = pn.Name() // the alias, if any
		}
	}
	fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func) // boolArg resolved it
	a.fn = fn.Name()
	if !is && fn.Signature().Recv() == nil {
		a.t = exprident.Print(call.Args[0]) // a testify function's TestingT
	}
	a.stops = fn.Pkg().Path() == testident.RequirePath
	garbled := is && strings.Contains(types.ExprString(arg), "%") // the whole text: Print shortens it
	what, advice := hidden(pass.TypesInfo, arg, a)
	switch {
	case what != "" && garbled:
		pass.Reportf(call.Pos(), "%s on %s prints no value when it fails; %s (Go code review: useful test failures); its %% also prints garbled (matryer/is#63)", name, what, advice)
	case what != "":
		pass.Reportf(call.Pos(), "%s on %s prints no value when it fails; %s (Go code review: useful test failures)", name, what, advice)
	case garbled:
		pass.Reportf(call.Pos(), "%s's argument has a %%, which matryer/is prints garbled (%%!C(MISSING)): it uses the source text as a format string; assert on the value with an if that calls t.Fatalf until matryer/is#63 ships", name)
	}
}

// boolArg returns the argument of call when call is matryer/is's
// (*I).True, or testify's assert or require True or False, function or
// method, given no message (which may print the value); is reports
// matryer/is, which has no False.
func boolArg(info *types.Info, call *ast.CallExpr) (arg ast.Expr, is, ok bool) {
	_, isSel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	fn, isFunc := typeutil.Callee(info, call).(*types.Func)
	if !isSel || !isFunc || fn.Name() != "True" && fn.Name() != "False" || fn.Pkg() == nil || len(call.Args) == 0 {
		return nil, false, false
	}
	method := fn.Signature().Recv() != nil
	switch lib := fn.Pkg().Path(); {
	case lib == isPath && method:
		return call.Args[0], true, true
	case lib != testident.AssertPath && lib != testident.RequirePath:
		return nil, false, false
	case method && len(call.Args) == 1:
		return call.Args[0], false, true
	case !method && len(call.Args) == 2: // after the TestingT
		return call.Args[1], false, true
	}
	return nil, false, false
}

// assertion is the True or False call being checked, as its advice names it.
type assertion struct {
	x       string // its package or receiver: assert, a, c
	fn      string // True or False
	t       string // a testify function's TestingT argument, or ""
	is      bool   // matryer/is, which has no Contains or NotEqual
	stops   bool   // testify's require, which stops at the first failure
	pkg     *types.Package
	imports map[string]string // the name the file binds to each imported path
}

// call returns the text of x.method(t, args...), t only for a testify
// function.
func (a assertion) call(method string, args ...string) string {
	if a.t != "" {
		args = append([]string{a.t}, args...)
	}
	return a.x + "." + method + "(" + strings.Join(args, ", ") + ")"
}

// hidden returns what arg, a True or False assertion's argument, is when its
// failure hides a value, and the advice naming the assertion that prints it.
// False(x) is checked as True(!x). Equal, NotEqual and Contains are advised
// only for basic operands.
func hidden(info *types.Info, arg ast.Expr, a assertion) (what, advice string) {
	negated := a.fn == "False"
	e := ast.Unparen(arg)
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.NOT {
		if call, ok := ast.Unparen(u.X).(*ast.CallExpr); ok {
			return callForm(info, call, a, !negated)
		}
		return "", "" // a negated comparison
	}
	switch e := e.(type) {
	case *ast.BinaryExpr:
		op := e.Op
		if negated { // && and || negated have no one-assertion form: ILLEGAL
			op = map[token.Token]token.Token{token.EQL: token.NEQ, token.NEQ: token.EQL}[op]
		}
		return comparison(info, e, op, a)
	case *ast.CallExpr:
		return callForm(info, e, a, negated)
	}
	return "", ""
}

// comparison is hidden for an && condition or an == or != comparison, op
// being e's operator as the assertion checks it (False negates it). An ==
// with a constant operand is advised as the whole call, the constant
// converted where its default type differs (typed).
func comparison(info *types.Info, e *ast.BinaryExpr, op token.Token, a assertion) (what, advice string) {
	what = map[token.Token]string{token.LAND: "an && condition", token.EQL: "an == comparison", token.NEQ: "a != comparison"}[e.Op]
	switch {
	case op == token.LAND:
		return what, a.split(e)
	case op == token.EQL && basic(info, e.X):
		return what, equal(info, e, a)
	case op != token.NEQ || constant(info, e.X) || constant(info, e.Y):
	case a.is:
		return what, "use an if that calls t.Fatalf with both values"
	case basic(info, e.X):
		return what, "use " + a.x + ".NotEqual"
	}
	return "", ""
}

// split is the advice for e, an && condition: one assertion per condition,
// where a later one cannot run after an earlier one failed.
func (a assertion) split(e *ast.BinaryExpr) string {
	switch {
	case a.is:
		return "use one assertion per condition, which is safe with is.New, whose assertions stop at the first failure, but not with is.NewRelaxed"
	case !a.stops:
		return "use one require assertion per condition, which stops at the first failure, or nest the later ones in if " + a.call("True", exprident.Print(first(e))) + " { … }: assert does not stop, so a later condition that relies on an earlier one would run anyway"
	}
	return "use one assertion per condition"
}

// equal is the advice for e, an == of basic operands: Equal, written out
// with the constant typed when an operand is one.
func equal(info *types.Info, e *ast.BinaryExpr, a assertion) string {
	got, want := e.X, e.Y
	if constant(info, got) {
		got, want = want, got
	}
	if !constant(info, want) {
		return "use " + a.x + ".Equal"
	}
	text, ok := a.typed(info, want)
	switch {
	case !ok:
		return "use " + a.x + ".Equal with the constant converted to the operand's type"
	case a.is:
		return "use " + a.call("Equal", exprident.Print(got), text)
	}
	return "use " + a.call("Equal", text, exprident.Print(got))
}

// first returns the leftmost condition of e, an && chain.
func first(e *ast.BinaryExpr) ast.Expr {
	for {
		x, ok := ast.Unparen(e.X).(*ast.BinaryExpr)
		if !ok || x.Op != token.LAND {
			return e.X
		}
		e = x
	}
}

// callForm is hidden for a call, negated or not, of valueCall's functions.
func callForm(info *types.Info, call *ast.CallExpr, a assertion, negated bool) (what, advice string) {
	method := "Contains"
	if negated {
		method = "NotContains"
	}
	switch fn := valueCall(info, call); {
	case fn == "", len(call.Args) != 2: // a multi-value call, strings.Contains(pair()), has no operands to name
	case a.is:
		return fn, "use an if that calls t.Fatalf with the values"
	case fn == "strings.HasPrefix", fn == "strings.HasSuffix":
		return fn, "pass " + a.x + "." + a.fn + " a message that prints the values"
	case !basic(info, call.Args[1]):
	case constant(info, call.Args[1]):
		if v, ok := a.typed(info, call.Args[1]); ok {
			return fn, "use " + a.call(method, exprident.Print(call.Args[0]), v)
		}
		return fn, "use " + a.x + "." + method + " with the constant converted to the slice's element type"
	default:
		return fn, "use " + a.x + "." + method
	}
	return "", ""
}

// typed returns the text of e, a constant, converted to its type, int64(5)
// or Kind("x"), unless e as an any already has that type: Equal and
// Contains take any, so without the conversion they compare an int with an
// int64 and fail where == holds. ok is false when the conversion is needed
// but the file cannot name the type (typeName).
func (a assertion) typed(info *types.Info, e ast.Expr) (text string, ok bool) {
	text, t := exprident.Print(e), info.TypeOf(e)
	if def, known := asAny(info, e); known && (def == nil || types.Identical(def, t)) {
		return text, true
	}
	name, ok := a.typeName(t)
	return name + "(" + text + ")", ok
}

// typeName returns t as the file writes it, through the name it imports
// t's package under, or false when the file cannot name t: t's package is
// not imported there, or t is unexported and of another package.
func (a assertion) typeName(t types.Type) (string, bool) {
	var obj *types.TypeName
	switch t := t.(type) {
	case *types.Named:
		obj = t.Obj()
	case *types.Alias:
		obj = t.Obj()
	}
	if obj != nil && obj.Pkg() != nil && obj.Pkg() != a.pkg && !obj.Exported() {
		return "", false
	}
	ok := true
	name := types.TypeString(t, func(p *types.Package) string {
		if p == a.pkg {
			return ""
		}
		name, imported := a.imports[p.Path()]
		ok = ok && imported
		return name
	})
	return name, ok
}

// asAny returns the type e, a constant, takes as an any, and whether that is
// read off e: an untyped constant's default type (types.Default; a rune
// constant's is rune), a basic literal's, the operand's of a unary +, -, ^ or
// !, or nil for a typed constant or a conversion, which keep their type. For
// any other constant expression ('w'+1, whose default is the larger kind of
// its operands) known is false, and typed always converts.
func asAny(info *types.Info, e ast.Expr) (t types.Type, known bool) {
	switch e := ast.Unparen(e).(type) {
	case *ast.SelectorExpr:
		return constAsAny(info, e.Sel) // a qualified constant, pkg.Name
	case *ast.Ident:
		return constAsAny(info, e)
	case *ast.BasicLit:
		lit := map[token.Token]types.BasicKind{
			token.INT: types.UntypedInt, token.FLOAT: types.UntypedFloat, token.IMAG: types.UntypedComplex,
			token.CHAR: types.UntypedRune, token.STRING: types.UntypedString,
		}
		return types.Default(types.Typ[lit[e.Kind]]), true
	case *ast.UnaryExpr:
		return asAny(info, e.X)
	case *ast.CallExpr:
		if info.Types[e.Fun].IsType() {
			return nil, true // a conversion: typed
		}
	}
	return nil, false
}

// constAsAny is asAny for id, naming a constant.
func constAsAny(info *types.Info, id *ast.Ident) (types.Type, bool) {
	c, ok := info.Uses[id].(*types.Const)
	if !ok {
		return nil, false
	}
	if b, _ := c.Type().(*types.Basic); b == nil || b.Info()&types.IsUntyped == 0 {
		return nil, true // a typed constant: KindX, time.Second
	}
	return types.Default(c.Type()), true
}

// valueCall returns the name of the function call invokes when that is
// strings.Contains, strings.HasPrefix, strings.HasSuffix or slices.Contains,
// or "".
func valueCall(info *types.Info, call *ast.CallExpr) string {
	if fn := objident.PkgFunc(info, call, "strings"); fn == "Contains" || fn == "HasPrefix" || fn == "HasSuffix" {
		return "strings." + fn
	}
	if objident.PkgFunc(info, call, "slices") == "Contains" {
		return "slices.Contains"
	}
	return ""
}

// basic reports whether e is a number, string or bool, for which
// reflect.DeepEqual, the comparison of Equal and Contains, is ==. For a
// pointer, interface or struct the advice would turn an identity check into
// a deep one, so it is not given.
func basic(info *types.Info, e ast.Expr) bool {
	b, ok := info.TypeOf(e).Underlying().(*types.Basic)
	return ok && b.Info()&(types.IsNumeric|types.IsString|types.IsBoolean) != 0
}

// constant reports whether e is a constant or nil: a != against it fails
// only when the other operand has that value, so nothing is hidden.
func constant(info *types.Info, e ast.Expr) bool {
	tv := info.Types[e]
	return tv.Value != nil || tv.IsNil()
}
