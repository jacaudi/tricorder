package testdouble

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports an exported test double in a production package.
var Analyzer = &analysis.Analyzer{
	Name: "testdouble",
	Doc:  "reports an exported fake, mock, stub, spy or dummy type in a production package; move it to a <pkg>test package or a _test.go file (Google best practices: test doubles)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-testdouble",
	Run:  run,
}

var (
	// doubleName matches a name that starts with a double's word followed by
	// the end of the name, a capital, a digit or an underscore (FakeStore,
	// not Mockingbird), or ends with one after a lowercase letter or a digit
	// (StoreFake). Case matters.
	doubleName = regexp.MustCompile(`^(Fake|Mock|Stub|Spy|Dummy)([\p{Lu}\p{Nd}_]|$)|[\p{Ll}\p{Nd}](Fakes?|Mocks?|Stubs?|Spy|Spies|Dummy|Dummies)$`)
	// doubleDoc matches a doc comment that defines its type, the first word,
	// as a double: "<T> is a fake …", not "tests inject a fake".
	doubleDoc = regexp.MustCompile(`(?i)^(\S+) is an? (fake|stub|mock|spy|dummy|test double)\b`)
)

func run(pass *analysis.Pass) (any, error) {
	pkg := pass.Pkg.Name()
	if strings.HasSuffix(pkg, "test") {
		return nil, nil
	}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || !ts.Name.IsExported() || types.IsInterface(pass.TypesInfo.TypeOf(ts.Name)) {
					continue
				}
				if doubleName.MatchString(ts.Name.Name) || defines(ts.Name.Name, doc(gd, ts)) {
					pass.Reportf(ts.Name.Pos(), "exported %s is a test double in a production package; move it to package %stest, or to a _test.go file if only this package's tests use it (Google best practices: test doubles)", ts.Name.Name, pkg)
				}
			}
		}
	}
	return nil, nil
}

// doc returns the doc comment of ts, a spec of gd, as go/doc reads it: the
// spec's own, or gd's when gd declares only ts.
func doc(gd *ast.GenDecl, ts *ast.TypeSpec) *ast.CommentGroup {
	if ts.Doc == nil && len(gd.Specs) == 1 {
		return gd.Doc
	}
	return ts.Doc
}

// defines reports whether the doc comment c defines the type name as a
// double. Its line breaks count as spaces.
func defines(name string, c *ast.CommentGroup) bool {
	m := doubleDoc.FindStringSubmatch(strings.Join(strings.Fields(c.Text()), " "))
	return len(m) > 1 && strings.EqualFold(m[1], name)
}
