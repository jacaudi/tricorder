package secretfield

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// formatIndex returns the format argument's index for the fmt functions this
// rule checks, or -1.
func formatIndex(name string) int {
	switch name {
	case "Printf", "Sprintf", "Errorf":
		return 0
	case "Fprintf", "Appendf":
		return 1
	default:
		return -1
	}
}

// checkPercentP reports a string-underlying Secret consumed by a %p verb in
// a constant fmt format: fmt handles %p before calling Format and prints the
// raw value.
func checkPercentP(pass *analysis.Pass, call *ast.CallExpr) {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "fmt" || call.Ellipsis.IsValid() {
		return
	}
	fi := formatIndex(fn.Name())
	if fi < 0 || fi >= len(call.Args) {
		return
	}
	format := pass.TypesInfo.Types[call.Args[fi]].Value
	if format == nil || format.Kind() != constant.String {
		return
	}
	verbs, ok := parseVerbs(constant.StringVal(format))
	if !ok {
		return
	}
	for i, verb := range verbs {
		ai := fi + 1 + i
		if ai >= len(call.Args) {
			return
		}
		if verb == 'p' && isStringSecret(pass.TypesInfo.TypeOf(call.Args[ai])) {
			pass.Reportf(call.Args[ai].Pos(), "%%p prints a Secret's raw value; use %%v (go-standards §15.2)")
		}
	}
}

// isStringSecret reports whether t is a Secret whose underlying type is
// string; %p on a []byte Secret or a pointer prints an address instead.
func isStringSecret(t types.Type) bool {
	return t != nil && isSecret(t) && isString(t)
}

// parseVerbs returns the verb of each argument-consuming directive in
// format, in order. It returns false when format uses an explicit argument
// index or a * width or precision, which this rule does not follow.
func parseVerbs(format string) ([]rune, bool) {
	var verbs []rune
	rs := []rune(format)
	for i := 0; i < len(rs); i++ {
		if rs[i] != '%' {
			continue
		}
		i++
		for i < len(rs) && strings.ContainsRune("+-# 0.123456789", rs[i]) {
			i++
		}
		if i >= len(rs) {
			return verbs, true
		}
		switch rs[i] {
		case '%':
			continue
		case '*', '[':
			return nil, false
		}
		verbs = append(verbs, rs[i])
	}
	return verbs, true
}
