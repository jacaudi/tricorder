package testident

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportMethods reports, at every call Method recognises, the receiver kind
// and the method name it returns, and at every function parameter IsPtr
// accepts for T or B, "is T" or "is B". analysistest checks both; a call or
// parameter with no want comment must produce nothing.
var reportMethods = &analysis.Analyzer{
	Name: "reportmethods",
	Doc:  "reports what testident.Method and testident.IsPtr find",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CallExpr:
					if recv, name := Method(pass.TypesInfo, n); recv != "" {
						pass.Reportf(n.Pos(), "%s %s", recv, name)
					}
				case *ast.FuncType:
					for _, field := range n.Params.List {
						for _, recv := range []Receiver{T, B} {
							if IsPtr(pass.TypesInfo.TypeOf(field.Type), recv) {
								pass.Reportf(field.Pos(), "is %s", recv)
							}
						}
					}
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestMethodAndIsPtr(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportMethods, "./...")
}

// reportCanStop reports, at every call canstop(e) in the testdata, whether
// CanStop accepts e's type.
var reportCanStop = &analysis.Analyzer{
	Name: "reportcanstop",
	Doc:  "reports what testident.CanStop finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "canstop" {
					verdict := "cannot stop"
					if CanStop(pass.TypesInfo.TypeOf(call.Args[0])) {
						verdict = "can stop"
					}
					pass.Reportf(call.Pos(), "%s", verdict)
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestCanStop(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "stop"), reportCanStop, "./...")
}

// reportStopsVia reports, at every call stopsvia(sel) in the testdata,
// whether StopsVia accepts the selector sel.
var reportStopsVia = &analysis.Analyzer{
	Name: "reportstopsvia",
	Doc:  "reports what testident.StopsVia finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "stopsvia" {
					verdict := "does not stop"
					if sel, ok := call.Args[0].(*ast.SelectorExpr); ok && StopsVia(pass.TypesInfo, sel) {
						verdict = "stops"
					}
					pass.Reportf(call.Pos(), "%s", verdict)
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestStopsVia(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "stopsvia"), reportStopsVia, "./...")
}

// reportStops reports "stops" at every call Stops accepts. analysistest
// checks the list; a call with no want comment must not stop the test.
var reportStops = &analysis.Analyzer{
	Name: "reportstops",
	Doc:  "reports what testident.Stops finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok && Stops(pass.TypesInfo, call) {
					pass.Reportf(call.Pos(), "stops")
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestStops(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "stops"), reportStops, "./...")
}

// reportAlwaysStops reports "always stops" at every call AlwaysStops
// accepts. analysistest checks the list; a call with no want comment must
// not stop the test on every path.
var reportAlwaysStops = &analysis.Analyzer{
	Name: "reportalwaysstops",
	Doc:  "reports what testident.AlwaysStops finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok && AlwaysStops(pass.TypesInfo, call) {
					pass.Reportf(call.Pos(), "always stops")
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestAlwaysStops(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "alwaysstops"), reportAlwaysStops, "./...")
}

// reportTable reports, at every range statement TableOf accepts, the table's
// shape; at every row, what Field returns for the field name; and at every
// key of a map table, the key. analysistest checks all three; a range
// TableOf rejects must produce nothing.
var reportTable = &analysis.Analyzer{
	Name: "reporttable",
	Doc:  "reports what testident.TableOf and Table.Field find",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					rng, ok := n.(*ast.RangeStmt)
					if !ok {
						return true
					}
					tbl, ok := TableOf(pass.TypesInfo, fn.Body, rng)
					if !ok {
						return true
					}
					pass.Reportf(rng.For, "table rows=%d map=%t key=%s value=%s", len(tbl.Rows), tbl.IsMap, varName(tbl.Key), varName(tbl.Value))
					if !tbl.IsMap && tbl.Keys != nil {
						pass.Reportf(rng.For, "keys set on a table that is not a map")
					}
					for i, row := range tbl.Rows {
						name := "-"
						if e := tbl.Field(row, "name"); e != nil {
							name = types.ExprString(e)
						}
						pass.Reportf(row.Lbrace, "row name=%s", name)
						if tbl.IsMap {
							pass.Reportf(tbl.Keys[i].Pos(), "key %s", types.ExprString(tbl.Keys[i]))
						}
					}
					return true
				})
			}
		}
		return nil, nil
	},
}

// varName returns v's name, or "-" for a nil variable.
func varName(v *types.Var) string {
	if v == nil {
		return "-"
	}
	return v.Name()
}

func TestTableOf(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "table"), reportTable, "./...")
}

func TestOuterBody(t *testing.T) {
	const src = `package p

func decl() {
	_ = func() { probe() }
}

var _ = func() { probe() }

var _ = probe()

func probe() int { return 0 }
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		callLine int // the line of the probe call
		want     int // the line of the returned body's opening brace; 0 for nil
	}{
		{name: "literal_in_a_declaration", callLine: 4, want: 3},
		{name: "package-level_literal", callLine: 7, want: 7},
		{name: "no_enclosing_function", callLine: 9, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *ast.BlockStmt
			ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok && fset.Position(call.Pos()).Line == tt.callLine {
					got = OuterBody(stack)
				}
				return true
			})
			line := 0
			if got != nil {
				line = fset.Position(got.Lbrace).Line
			}
			if line != tt.want {
				t.Errorf("OuterBody opens on line %d, want line %d", line, tt.want)
			}
		})
	}
}

func TestIsDoublePackage(t *testing.T) {
	tests := []struct {
		name string
		pkg  string
		want bool
	}{
		{"suffix-test", "footest", true},
		{"exactly-test", "test", true},
		{"latest-known-miss", "latest", true},
		{"plain-name", "foo", false},
		{"testing-not-suffix", "testing", false},
		{"tests-not-suffix", "tests", false},
		{"case-sensitive", "fooTest", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsDoublePackage(tt.pkg); got != tt.want {
				t.Errorf("IsDoublePackage(%q) = %v, want %v", tt.pkg, got, tt.want)
			}
		})
	}
}

func TestIsTestName(t *testing.T) {
	tests := []struct {
		name   string
		fn     string
		prefix string
		want   bool
	}{
		{"prefix-alone", "Test", "Test", true},
		{"upper-after-prefix", "TestFoo", "Test", true},
		{"underscore-after-prefix", "Test_foo", "Test", true},
		{"digit-after-prefix", "Test1", "Test", true},
		{"non-ASCII-upper-after-prefix", "TestÉtoile", "Test", true},
		{"lower-after-prefix", "Testfoo", "Test", false},
		{"non-ASCII-lower-after-prefix", "Testétoile", "Test", false},
		{"other-prefix", "BenchmarkFoo", "Test", false},
		{"benchmark", "BenchmarkFoo", "Benchmark", true},
		{"fuzz-lower", "Fuzzy", "Fuzz", false},
		{"prefix-case-sensitive", "testFoo", "Test", false},
		{"empty", "", "Test", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsTestName(tt.fn, tt.prefix); got != tt.want {
				t.Errorf("IsTestName(%q, %q) = %v, want %v", tt.fn, tt.prefix, got, tt.want)
			}
		})
	}
}
