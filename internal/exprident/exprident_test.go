package exprident

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/types"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportJudgements reports, at every call of the testdata's probe functions,
// what this package decides about the call's arguments: same(a, b) reports
// Same, pure(e) Pure, isint(e, n) IsInt, ref(e) IsRef and Direct, addr(e)
// AddressOf, part(root, e) PartOf with root as the root, indexable(e)
// Indexable, owntype(e) and owntypeOf[F](e) OwnType, instance(e) and
// instanceOf[F](e) Instance and its type argument count, callfree(e) CallFree,
// show(e) Print, panicfree(e) PanicFree, and the second pair(key, e) with a given key reports Same for
// the two e.
// analysistest checks each report.
var reportJudgements = &analysis.Analyzer{
	Name: "reportjudgements",
	Doc:  "reports what exprident decides for each probe call",
	Run: func(pass *analysis.Pass) (any, error) {
		info := pass.TypesInfo
		pairs := map[string]ast.Expr{}
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				fun := call.Fun
				if ix, ok := fun.(*ast.IndexExpr); ok {
					fun = ix.X // owntypeOf[F](e)
				}
				id, ok := fun.(*ast.Ident)
				if !ok {
					return true
				}
				switch id.Name {
				case "same":
					pass.Reportf(call.Pos(), "%s", verdict(Same(info, call.Args[0], call.Args[1]), "same"))
				case "pure":
					pass.Reportf(call.Pos(), "%s", verdict(Pure(info, call.Args[0]), "pure"))
				case "isint":
					n, _ := constant.Int64Val(info.Types[call.Args[1]].Value)
					pass.Reportf(call.Pos(), "%s", verdict(IsInt(info, call.Args[0], n), fmt.Sprintf("int %d", n)))
				case "ref":
					pass.Reportf(call.Pos(), "%s", refVerdict(info, call.Args[0]))
				case "addr":
					if x := AddressOf(info, call.Args[0]); x != nil {
						pass.Reportf(call.Pos(), "address of %s", types.ExprString(x))
					} else {
						pass.Reportf(call.Pos(), "no address")
					}
				case "part":
					root := call.Args[0]
					isRoot := func(e ast.Expr) bool { return Same(info, e, root) }
					pass.Reportf(call.Pos(), "%s", verdict(PartOf(info, call.Args[1], isRoot), "part"))
				case "indexable":
					pass.Reportf(call.Pos(), "%s", Indexable(call.Args[0]))
				case "owntype", "owntypeOf":
					pass.Reportf(call.Pos(), "%s", verdict(OwnType(info, call.Args[0]), "own type"))
				case "instance", "instanceOf":
					if inst, ok := Instance(info, call.Args[0]); ok {
						pass.Reportf(call.Pos(), "instance %d", inst.TypeArgs.Len())
					} else {
						pass.Reportf(call.Pos(), "not instance")
					}
				case "show":
					pass.Reportf(call.Pos(), "print %s", Print(call.Args[0]))
				case "callfree":
					pass.Reportf(call.Pos(), "%s", verdict(CallFree(info, call.Args[0]), "call free"))
				case "panicfree":
					pass.Reportf(call.Pos(), "%s", verdict(PanicFree(info, call.Args[0]), "panic free"))
				case "pair":
					key := constant.StringVal(info.Types[call.Args[0]].Value)
					if first, ok := pairs[key]; ok {
						pass.Reportf(call.Pos(), "%s", verdict(Same(info, first, call.Args[1]), "same"))
					} else {
						pairs[key] = call.Args[1]
					}
				}
				return true
			})
		}
		return nil, nil
	},
}

// refVerdict asks IsRef and Direct separately, so a Direct that accepted a
// non-reference would show as "not ref, direct".
func refVerdict(info *types.Info, e ast.Expr) string {
	ref, direct := IsRef(e), Direct(info, e)
	switch {
	case !ref && direct:
		return "not ref, direct"
	case !ref:
		return "not ref"
	case direct:
		return "ref direct"
	}
	return "ref indirect"
}

func verdict(ok bool, word string) string {
	if ok {
		return word
	}
	return "not " + word
}

func TestJudgements(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportJudgements, "./...")
}

func TestCallee(t *testing.T) {
	long := "aVeryLongReceiverVariableNameForThisTest"
	tests := []struct {
		fun  string
		want string
	}{
		{fun: "fmt.Println", want: "fmt.Println"},
		{fun: "(logger.Log)", want: "(logger.Log)"},
		{fun: long + ".Println", want: "….Println"},
		{fun: "(" + long + ".Println)", want: "….Println"},
		{fun: long + "AndMore", want: long + "AndMore"},
		{fun: "pkg.Do[" + long + "]", want: "pkg.Do"},
		{fun: long + ".Do[int, string]", want: "….Do"},
		{fun: "fns[len(names)+len(names)+len(names)+len(names)]", want: "fns"},
		{fun: "handler(" + long + ")", want: "…"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			fun, err := parser.ParseExpr(tt.fun)
			if err != nil {
				t.Fatalf("parse %s: %v", tt.fun, err)
			}
			if got := Callee(fun); got != tt.want {
				t.Errorf("Callee(%s) = %q, want %q", tt.fun, got, tt.want)
			}
		})
	}
}
