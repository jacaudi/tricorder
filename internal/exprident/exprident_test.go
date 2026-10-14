package exprident

import (
	"fmt"
	"go/ast"
	"go/constant"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportJudgements reports, at every call of the testdata's probe functions,
// what this package decides about the call's arguments: same(a, b) reports
// Same, pure(e) Pure, isint(e, n) IsInt, and the second pair(key, e) with a
// given key reports Same for the two e. analysistest checks each report.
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
				id, ok := call.Fun.(*ast.Ident)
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

func verdict(ok bool, word string) string {
	if ok {
		return word
	}
	return "not " + word
}

func TestJudgements(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportJudgements, "./...")
}
