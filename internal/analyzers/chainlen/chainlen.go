package chainlen

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// maxCalls is the longest builder chain go-standards §5.2 allows.
const maxCalls = 6

// Analyzer reports a builder chain of more than six calls.
var Analyzer = &analysis.Analyzer{
	Name: "chainlen",
	Doc: `reports a builder chain of more than six calls in one expression

A chain of calls x.A().B()…, each after the first a method called on the
result of the one before, of more than six calls in all (the first call, a
function or a method, counts) in a non-test, non-generated file, where every
call after the first but the last returns the type the first call returns →
one diagnostic at the chain's first call. The last call may return anything,
so a chain that ends in Build() is reported; a call that returns another type
before the last ends the builder, and the calls on that product are not
counted. A conversion, a builtin and a call of a function-typed field are not
links of a chain. Calls in the arguments are chains of their own.

Splitting a chain into statements on a saved builder value (b = b.X()) keeps
the behaviour of a builder whose methods return the receiver or a value of the
same type, for a pointer builder and a value builder alike, since each
statement assigns the result back.

(go-standards §5.2)`,
	URL: rulesurl.TR("chainlen"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		reported := map[*ast.CallExpr]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || reported[call] {
				return true
			}
			// The outermost call is visited first, so the longest chain wins.
			if chain := spine(pass.TypesInfo, call); len(chain) > maxCalls && builder(pass.TypesInfo, chain) {
				pass.Reportf(chain[0].Pos(), "builder chain of %d calls; split it into statements of at most six calls (go-standards §5.2)", len(chain))
				for _, c := range chain {
					reported[c] = true
				}
			}
			return true
		})
	}
	return nil, nil
}

// spine returns the calls of the chain that ends in call, the first call first.
func spine(info *types.Info, call *ast.CallExpr) []*ast.CallExpr {
	var chain []*ast.CallExpr
	for ; call != nil; call = receiverCall(info, call) {
		chain = append(chain, call)
	}
	slices.Reverse(chain)
	return chain
}

// receiverCall returns the call whose result call invokes a method on, or nil
// when call is not a method call on a call's result. A conversion or a
// builtin is not a call of a chain.
func receiverCall(info *types.Info, call *ast.CallExpr) *ast.CallExpr {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	if s := info.Selections[sel]; s == nil || s.Kind() != types.MethodVal {
		return nil
	}
	recv, ok := ast.Unparen(sel.X).(*ast.CallExpr)
	if !ok || info.Types[recv.Fun].IsType() || info.Types[recv.Fun].IsBuiltin() {
		return nil
	}
	return recv
}

// builder reports whether every call of chain between the first and the last
// returns the type the first returns.
func builder(info *types.Info, chain []*ast.CallExpr) bool {
	first := info.TypeOf(chain[0])
	for _, c := range chain[1 : len(chain)-1] {
		if !types.Identical(info.TypeOf(c), first) {
			return false
		}
	}
	return true
}
