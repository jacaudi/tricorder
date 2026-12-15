package logandreturn

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports an error that is logged and then returned.
var Analyzer = &analysis.Analyzer{
	Name: "logandreturn",
	Doc: `reports an error that is logged and then returned in the same statement list

Error passed to a logging call (log, log/slog, zap, logr, logrus, zerolog,
klog; not Fatal*, Panic*, Exit*, New*, Set*, With*, Default*; t.Log is not a
logger) and returned by a later return in the same statement list, as itself,
a fmt.Errorf / errors.Join argument or a composite-literal value, with no
assignment between

Handle an error once.

(Uber: handle errors once)`,
	URL: rulesurl.TR("logandreturn"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		stmtident.Lists(f, func(list []ast.Stmt) {
			for i, stmt := range list {
				if call := loggingCall(pass.TypesInfo, stmt); call != nil {
					check(pass, call, list[i+1:])
				}
			}
		})
	}
	return nil, nil
}

// check reports call when a return among rest, the statements after it in
// its list, carries an error variable the call logs, and no statement before
// that return assigns the variable.
func check(pass *analysis.Pass, call *ast.CallExpr, rest []ast.Stmt) {
	info := pass.TypesInfo
	logged := loggedErrors(info, chain(call))
	for _, stmt := range rest {
		if len(logged) == 0 {
			return
		}
		if ret, ok := stmt.(*ast.ReturnStmt); ok {
			for _, e := range logged {
				if slices.ContainsFunc(ret.Results, func(r ast.Expr) bool { return carries(info, r, e) }) {
					pass.Reportf(call.Pos(), "%s is logged here and returned on line %d; handle an error once: return it with context and let the caller log it, or log it and stop returning it (Uber: handle errors once)", e.Name(), pass.Fset.Position(ret.Pos()).Line)
					return
				}
			}
		}
		logged = slices.DeleteFunc(logged, func(e *types.Var) bool { return assigns(info, stmt, e) })
	}
}

// loggingCall returns the call stmt makes when stmt is an expression
// statement whose call is a logging call: its function or method is declared
// in a logging package and is not named New*, Set*, With* or Default*, and no
// call in its receiver chain is a logging package's Fatal*, Panic* or Exit*,
// as zerolog's log.Fatal().Msg("…") is.
func loggingCall(info *types.Info, stmt ast.Stmt) *ast.CallExpr {
	es, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return nil
	}
	call, ok := ast.Unparen(es.X).(*ast.CallExpr)
	if !ok {
		return nil
	}
	fn := loggerFunc(info, call)
	if fn == nil || hasPrefix(fn.Name(), "New", "Set", "With", "Default") {
		return nil
	}
	for _, c := range chain(call) {
		if fn := loggerFunc(info, c); fn != nil && hasPrefix(fn.Name(), "Fatal", "Panic", "Exit") {
			return nil
		}
	}
	return call
}

// loggerFunc returns the function or method call invokes, resolved by
// object, when it is declared in a logging package (design §6.2; the set is
// private to this rule, D170).
func loggerFunc(info *types.Info, call *ast.CallExpr) *types.Func {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || fn.Pkg() == nil {
		return nil
	}
	switch fn.Pkg().Path() {
	case
		"log", "log/slog", "go.uber.org/zap", "github.com/go-logr/logr", "github.com/sirupsen/logrus",
		"github.com/rs/zerolog", "github.com/rs/zerolog/log", "k8s.io/klog/v2":
		return fn
	}
	return nil
}

func hasPrefix(name string, prefixes ...string) bool {
	return slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(name, p) })
}

// chain returns call and the calls of its receiver chain, outermost first:
// log.Error().Err(err).Msg("…") gives Msg, Err and Error.
func chain(call *ast.CallExpr) []*ast.CallExpr {
	calls := []*ast.CallExpr{call}
	for {
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return calls
		}
		inner, ok := ast.Unparen(sel.X).(*ast.CallExpr)
		if !ok {
			return calls
		}
		calls = append(calls, inner)
		call = inner
	}
}

// loggedErrors returns, in source order and each once, the variables whose
// type implements error that the arguments of calls mention. A field may be
// among them (a key in T{Err: err}), but no return carries a field: carries
// matches identifiers that denote variables.
func loggedErrors(info *types.Info, calls []*ast.CallExpr) []*types.Var {
	var vars []*types.Var
	for _, call := range slices.Backward(calls) {
		for _, arg := range call.Args {
			ast.Inspect(arg, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				if !ok {
					return true
				}
				v, ok := info.Uses[id].(*types.Var)
				if ok && typeident.ImplementsError(v.Type()) && !slices.Contains(vars, v) {
					vars = append(vars, v)
				}
				return true
			})
		}
	}
	return vars
}

// carries reports whether the returned expression r carries e: r is e, a
// fmt.Errorf or errors.Join call with e as an argument, or a composite
// literal, or & of one, with e as an element or field value. err != nil and
// errors.Is(err, X) do not carry err.
func carries(info *types.Info, r ast.Expr, e *types.Var) bool {
	is := func(x ast.Expr) bool { return stmtident.IsVar(info, x, e) }
	switch r := ast.Unparen(r).(type) {
	case *ast.Ident:
		return is(r)
	case *ast.CallExpr:
		if objident.PkgFunc(info, r, "fmt") == "Errorf" || objident.PkgFunc(info, r, "errors") == "Join" {
			return slices.ContainsFunc(r.Args, is)
		}
	case *ast.CompositeLit:
		return slices.ContainsFunc(r.Elts, func(elt ast.Expr) bool {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				elt = kv.Value
			}
			return is(elt)
		})
	case *ast.UnaryExpr:
		if lit, ok := ast.Unparen(r.X).(*ast.CompositeLit); ok && r.Op == token.AND {
			return carries(info, lit, e)
		}
	}
	return false
}

// assigns reports whether an assignment anywhere in stmt assigns v.
func assigns(info *types.Info, stmt ast.Stmt, v *types.Var) bool {
	found := false
	ast.Inspect(stmt, func(n ast.Node) bool {
		if as, ok := n.(*ast.AssignStmt); ok && slices.ContainsFunc(as.Lhs, func(lhs ast.Expr) bool { return stmtident.IsVar(info, lhs, v) }) {
			found = true
		}
		return !found
	})
	return found
}
