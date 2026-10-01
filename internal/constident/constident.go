package constident

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// String returns e's value when e is a constant string expression. A nil e
// is not one.
func String(info *types.Info, e ast.Expr) (string, bool) {
	v := info.Types[e].Value
	if v == nil || v.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(v), true
}

// IsTrue reports whether e is the constant true. A nil e is not.
func IsTrue(info *types.Info, e ast.Expr) bool {
	v := info.Types[e].Value
	return v != nil && v.Kind() == constant.Bool && constant.BoolVal(v)
}
