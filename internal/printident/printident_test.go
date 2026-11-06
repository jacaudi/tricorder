package printident

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/printf"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/constident"
)

// reportSplit reports, at every call Split accepts, the callee's name, its
// kind, how many arguments lead and fill the operands, whether the call
// spreads a slice, and the verbs of a constant format ("-" for none), each
// written as its rune and operand index with # for the flag. A call Split
// rejects whose callee printf's Kind classifies is reported as rejected, and
// a Leading or Operands that an append would write through into call.Args
// is reported too.
var reportSplit = &analysis.Analyzer{
	Name:     "reportsplit",
	Doc:      "reports what printident.Split finds",
	Requires: []*analysis.Analyzer{printf.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		res, ok := pass.ResultOf[printf.Analyzer].(*printf.Result)
		if !ok {
			return nil, errors.New("printf analyzer result missing")
		}
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				c, ok := Split(pass.TypesInfo, res, call)
				if !ok {
					if fn, isFn := typeutil.Callee(pass.TypesInfo, call).(*types.Func); isFn && res.Kind(fn) != printf.KindNone {
						pass.Reportf(call.Pos(), "%s %s rejected", fn.Name(), res.Kind(fn))
					}
					return true
				}
				if cap(c.Leading) != len(c.Leading) || cap(c.Operands) != len(c.Operands) {
					pass.Reportf(call.Pos(), "append to Leading or Operands would write into call.Args")
				}
				pass.Reportf(call.Pos(), "%s %s lead=%d ops=%d spread=%t verbs=%s",
					c.Fn.Name(), c.Kind, len(c.Leading), len(c.Operands), c.Spread, verbs(pass.TypesInfo, c))
				return true
			})
		}
		return nil, nil
	},
}

// verbs prints the verbs of c's constant format, or "-".
func verbs(info *types.Info, c Call) string {
	format, ok := constident.String(info, c.Format)
	if !ok {
		return "-"
	}
	vs, ok := Verbs(format, len(c.Operands))
	if !ok {
		return "bad"
	}
	var out []string
	for _, v := range vs {
		s := fmt.Sprintf("%c%d", v.R, v.Arg)
		if v.Sharp {
			s += "#"
		}
		out = append(out, s)
	}
	return strings.Join(out, ",")
}

func TestSplit(t *testing.T) {
	t.Run("funcs", func(t *testing.T) {
		withFuncs(t, "notef")
		analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportSplit, "./...")
	})
	if funcs := printf.Analyzer.Flags.Lookup("funcs").Value.String(); strings.Contains(funcs, "notef") {
		t.Errorf("printf funcs = %q after the subtest; want notef removed", funcs)
	}
}

// withFuncs adds name to printf's funcs flag, as -printf.funcs=name does, and
// removes it when t ends. The flag's value is printf's map of print function
// names, with no way to remove a name, so the cleanup deletes the entry
// through reflect.
func withFuncs(t *testing.T, name string) {
	t.Helper()
	if err := printf.Analyzer.Flags.Set("funcs", name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		names := reflect.ValueOf(printf.Analyzer.Flags.Lookup("funcs").Value)
		names.SetMapIndex(reflect.ValueOf(name), reflect.Value{})
	})
}

func TestTextMethod(t *testing.T) {
	const src = `package p

type Value struct{}

func (Value) String() string { return "" }

type Ptr struct{}

func (*Ptr) String() string { return "" }

type Both struct{}

func (Both) String() string { return "" }

func (Both) Error() string { return "" }

type Arg struct{}

func (Arg) String(n int) string { return "" }

type Stringer interface{ String() string }

type Mixed struct{}

func (Mixed) Error() int { return 0 }

func (Mixed) String() string { return "" }
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := new(types.Config).Check("p", fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	named := func(name string) types.Type { return pkg.Scope().Lookup(name).Type() }
	tests := []struct {
		name string
		t    types.Type
		want string
	}{
		{name: "value_method", t: named("Value"), want: "String"},
		{name: "pointer_method_on_the_value", t: named("Ptr"), want: ""},
		{name: "pointer_method_on_the_pointer", t: types.NewPointer(named("Ptr")), want: "String"},
		{name: "Error_before_String", t: named("Both"), want: "Error"},
		{name: "String_with_a_parameter", t: named("Arg"), want: ""},
		{name: "bad_Error_then_String", t: named("Mixed"), want: "String"},
		{name: "interface", t: named("Stringer"), want: "String"},
		{name: "error", t: types.Universe.Lookup("error").Type(), want: "Error"},
		{name: "string", t: types.Typ[types.String], want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TextMethod(tt.t); got != tt.want {
				t.Errorf("TextMethod(%s) = %q, want %q", tt.t, got, tt.want)
			}
		})
	}
}
