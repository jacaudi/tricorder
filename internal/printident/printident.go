package printident

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis/passes/printf"
	"golang.org/x/tools/go/types/typeutil"
)

// Call is a print or printf call split into its arguments. Leading and
// Operands are clipped sub-slices of the call's arguments, so appending to
// them copies.
type Call struct {
	// Fn is the callee; for an instantiated generic callee, its generic
	// origin.
	Fn *types.Func
	// Kind is printf's Kind of Fn. fmt.Errorf is KindPrintf there, so a
	// caller that must tell Errorf apart matches it by object.
	Kind printf.Kind
	// Leading are the arguments before Format, such as the writer of
	// fmt.Fprintf, or before the operands of a KindPrint call.
	Leading []ast.Expr
	// Format is the format argument; nil for KindPrint.
	Format ast.Expr
	// Operands are the arguments in the variadic position; nil when Spread.
	Operands []ast.Expr
	// Spread reports whether the call ends in args..., passing a slice as
	// the operands.
	Spread bool
}

// Split splits call into its arguments when it calls a function or method
// that printf's res classifies as a print or printf function, wrappers
// included, and whose signature fits that kind: variadic with a final
// ...any parameter, just after a string format parameter for KindPrintf and
// KindErrorf. The signature is call.Fun's type, as printf reads it, so a
// method expression's receiver is a leading argument. Split reports false
// for every other call, including a call through a func value, a call whose
// one argument is a multi-value call, and a function that printf's -funcs
// flag names but whose signature does not fit.
func Split(info *types.Info, res *printf.Result, call *ast.CallExpr) (Call, bool) {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok {
		return Call{}, false
	}
	kind := res.Kind(fn)
	sig, ok := info.TypeOf(call.Fun).(*types.Signature)
	if kind == printf.KindNone || !ok || !sig.Variadic() || !anySlice(sig.Params().At(sig.Params().Len()-1).Type()) {
		return Call{}, false
	}
	if len(call.Args) == 1 {
		if _, multi := info.TypeOf(call.Args[0]).(*types.Tuple); multi {
			return Call{}, false
		}
	}
	first := sig.Params().Len() - 1 // the variadic position
	lead := first
	c := Call{Fn: fn, Kind: kind, Spread: call.Ellipsis.IsValid()}
	if kind != printf.KindPrint {
		if first < 1 || !isString(sig.Params().At(first-1).Type()) {
			return Call{}, false
		}
		lead, c.Format = first-1, call.Args[first-1]
	}
	// Clipped: an append must not write into call.Args, which every
	// analyzer of the package shares.
	c.Leading = slices.Clip(call.Args[:lead])
	if !c.Spread {
		c.Operands = slices.Clip(call.Args[first:])
	}
	return c, true
}

// anySlice reports whether t, a variadic parameter's type, is []any.
func anySlice(t types.Type) bool {
	s, ok := t.(*types.Slice)
	if !ok {
		return false
	}
	iface, ok := types.Unalias(s.Elem()).(*types.Interface)
	return ok && iface.Empty()
}

// isString reports whether t's underlying type is string.
func isString(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsString != 0
}

// TextMethod returns the method fmt prints a t value through for %v, %s, %q,
// %x and %X and for print-kind calls, when no Format method or %#v
// intervenes: "Error" or "String", checked in fmt's order, when t's method
// set has Error() string or String() string, else "".
func TextMethod(t types.Type) string {
	ms := types.NewMethodSet(t)
	for _, name := range []string{"Error", "String"} {
		sel := ms.Lookup(nil, name)
		if sel == nil {
			continue
		}
		sig, ok := sel.Type().(*types.Signature)
		if !ok {
			continue
		}
		returnsString := sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.String])
		if sig.Params().Len() == 0 && returnsString {
			return name
		}
	}
	return ""
}
