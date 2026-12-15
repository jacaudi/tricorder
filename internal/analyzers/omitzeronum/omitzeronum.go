package omitzeronum

import (
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports omitempty on a bool or numeric json field.
var Analyzer = &analysis.Analyzer{
	Name: "omitzeronum",
	Doc: `reports a json omitempty tag on a bool or numeric field; use omitzero

A struct field whose json tag has the omitempty option and whose type's
underlying type is bool or a real numeric basic type (int, uint and float
kinds, a defined type over one, an alias of one) in a file whose Go version is
at least 1.24 → one diagnostic per field, at the tag, asking for omitzero. For
such a type omitempty and omitzero omit exactly the same values, the zero
value, so the change keeps the behaviour. A type with an IsZero() bool method
is skipped: omitzero would call it and omit what it says, not the zero value.
A complex kind is skipped: encoding/json's omitempty never omits a complex
value, so omitzero would change the output (D135). A tag that already has
omitzero is not reported. Struct and time.Time fields
are modernize's omitzero; strings, slices and maps keep omitempty. Test files
are checked too; generated files are not.

(modern-go-guidelines Go 1.24)`,
	URL: rulesurl.TR("omitzeronum"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, "go1.24") {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if field, ok := n.(*ast.Field); ok && field.Tag != nil {
				check(pass, field)
			}
			return true
		})
	}
	return nil, nil
}

// check reports field when its json tag has omitempty and its type is a bool
// or numeric type without an IsZero method. A parameter list's Field has no
// tag, so only struct fields get here.
func check(pass *analysis.Pass, field *ast.Field) {
	tag, err := strconv.Unquote(field.Tag.Value)
	if err != nil {
		return
	}
	json, ok := lookup(tag, "json")
	if !ok {
		return
	}
	_, options, _ := strings.Cut(json, ",")
	opts := strings.Split(options, ",")
	if !slices.Contains(opts, "omitempty") || slices.Contains(opts, "omitzero") {
		return
	}
	t := pass.TypesInfo.TypeOf(field.Type)
	if t == nil || !isBoolOrNumber(t) || hasIsZero(t) {
		return
	}
	pass.Reportf(field.Tag.Pos(), "json tag on %s uses omitempty on a %s field; use omitzero, which omits the same zero value (Go 1.24)", names(field), exprident.Print(field.Type))
}

// names returns the field's names, or its type's name when it is embedded.
func names(field *ast.Field) string {
	if len(field.Names) == 0 {
		return exprident.Print(field.Type)
	}
	list := make([]string, len(field.Names))
	for i, name := range field.Names {
		list[i] = name.Name
	}
	return strings.Join(list, ", ")
}

// isBoolOrNumber reports whether t's underlying type is bool or a real numeric
// basic type; a complex kind is not: omitempty never omits one.
func isBoolOrNumber(t types.Type) bool {
	basic, ok := t.Underlying().(*types.Basic)
	return ok && basic.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat) != 0
}

// hasIsZero reports whether t, or *t, has a method IsZero() bool.
func hasIsZero(t types.Type) bool {
	obj, _, _ := types.LookupFieldOrMethod(t, true, nil, "IsZero")
	fn, ok := obj.(*types.Func)
	if !ok {
		return false
	}
	sig := fn.Signature()
	return sig.Params().Len() == 0 && sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool])
}

// lookup returns the value of key in the struct tag, as reflect.StructTag's
// Lookup does; depguard keeps reflect out of library code (go-standards §5.4).
// A malformed tag has no key after the point where it breaks.
func lookup(tag, key string) (string, bool) {
	for {
		name, rest, found := strings.Cut(strings.TrimLeft(tag, " "), ":")
		if !found || name == "" || strings.ContainsAny(name, ` "`) || !strings.HasPrefix(rest, `"`) {
			return "", false
		}
		end := 1
		for end < len(rest) && rest[end] != '"' {
			if rest[end] == '\\' {
				end++
			}
			end++
		}
		if end >= len(rest) {
			return "", false
		}
		if name == key {
			value, err := strconv.Unquote(rest[:end+1])
			return value, err == nil
		}
		tag = rest[end+1:]
	}
}
